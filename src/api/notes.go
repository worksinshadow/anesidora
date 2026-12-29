package api

import (
	"net/http"
	"strings"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
)

// maxNoteBytes caps a shared note so a note gift can't be used as bulk storage.
const maxNoteBytes = 64 << 10 // 64 KB

// rawString returns a payload value without trimming, so note text keeps its
// original whitespace.
func rawString(value any) string {
	s, _ := value.(string)
	return s
}

// apiNote creates a text-only gift. There is no file: the note body is stored
// directly (sealed with AES-GCM when a password is set).
func apiNote(a *app.App) constellation.HandlerApi {
	return throttle(a, 12, 10*time.Minute, func(r *constellation.Request, w constellation.Response) {
		user, ok := auth.CurrentUser(r, a.DB)
		if !ok {
			if wantsJSON(r) || (*http.Request)(r).Header.Get("Sec-Fetch-Mode") != "navigate" {
				writeError(w, http.StatusUnauthorized, "please sign in to send a gift")
				return
			}
			http.Redirect(w, (*http.Request)(r), "/login?next=/upload", http.StatusSeeOther)
			return
		}

		payload, err := decodeFormOrJSON(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		title := asString(payload["name"])
		if title == "" {
			writeError(w, http.StatusBadRequest, "please give your note a title")
			return
		}
		if len(title) > 255 {
			writeError(w, http.StatusBadRequest, "title is too long")
			return
		}

		note := rawString(payload["note"])
		if strings.TrimSpace(note) == "" {
			writeError(w, http.StatusBadRequest, "write something to share")
			return
		}
		if len(note) > maxNoteBytes {
			writeError(w, http.StatusBadRequest, "note is too large (64 KB maximum)")
			return
		}

		description := asString(payload["description"])
		if len(description) > 2000 {
			writeError(w, http.StatusBadRequest, "description must be at most 2000 characters")
			return
		}

		expiresAt, err := app.ExpirationFromPreset(asString(payload["expiration"]), asInt(payload["custom_hours"]), asString(payload["custom_datetime"]))
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		isPublic, err := parseVisibility(asString(payload["visibility"]))
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		customLink, err := app.CleanSlug(asString(payload["custom_link"]))
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if customLink != "" && slugTaken(a, customLink) {
			writeError(w, http.StatusConflict, "that custom link is already taken; pick another or leave it blank for a random link")
			return
		}

		password := rawString(payload["password"])
		if password != "" && (len(password) < 4 || len(password) > 128) {
			writeError(w, http.StatusBadRequest, "password must be between 4 and 128 characters")
			return
		}

		var passwordHash *string
		noteBody := note
		if password != "" {
			hash, err := auth.HashPassword(password)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "could not protect note")
				return
			}
			sealed, err := app.EncryptNote(note, password)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "could not seal note")
				return
			}
			noteBody = sealed
			passwordHash = &hash
		}

		userID := user.ID
		record := store.File{
			UserID:       &userID,
			UploaderName: user.DisplayName,
			Name:         title,
			OriginalName: title,
			Description:  description,
			FileChunk:    "[]",
			Kind:         "note",
			NoteBody:     noteBody,
			PasswordHash: passwordHash,
			ExpiresAt:    expiresAt,
			SizeBytes:    int64(len(note)),
			MimeType:     "text/plain; charset=utf-8",
			IsPublic:     isPublic,
		}
		_ = saveFileRecord(a, r, w, record, customLink)
	})
}

// noteEditError carries an HTTP status alongside a user-facing message.
type noteEditError struct {
	status  int
	message string
}

func (e *noteEditError) Error() string { return e.message }

// applyNoteEdits applies note content and password changes to a note gift.
//
// Sealed notes require the current password for any content change, rotation,
// or removal:
//   - remove_password: decrypts back to raw text and clears the hash.
//   - new_password:    re-seals the content under the new password.
//   - new content:     re-seals under the current password.
//
// Open notes keep raw text unless a new_password is supplied, which seals them.
func applyNoteEdits(f *store.File, payload map[string]any) error {
	_, noteProvided := payload["note"]
	newNote := rawString(payload["note"])
	noteChanged := noteProvided && strings.TrimSpace(newNote) != ""
	if noteChanged && len(newNote) > maxNoteBytes {
		return &noteEditError{http.StatusBadRequest, "note is too large (64 KB maximum)"}
	}

	removePassword := false
	switch v := payload["remove_password"].(type) {
	case bool:
		removePassword = v
	case string:
		removePassword = v == "true" || v == "on" || v == "1"
	}
	currentPassword := rawString(payload["current_password"])
	newPassword := rawString(payload["new_password"])

	if f.Sealed() {
		if removePassword || newPassword != "" || noteChanged {
			if currentPassword == "" {
				return &noteEditError{http.StatusBadRequest, "enter the current password to change this sealed note"}
			}
			if !auth.VerifyPassword(currentPassword, *f.PasswordHash) {
				return &noteEditError{http.StatusUnauthorized, "invalid password"}
			}
		}
		switch {
		case removePassword:
			body := newNote
			if !noteChanged {
				plaintext, err := app.DecryptNote(f.NoteBody, currentPassword)
				if err != nil {
					return &noteEditError{http.StatusBadRequest, "could not unseal the note"}
				}
				body = plaintext
			}
			f.NoteBody = body
			f.PasswordHash = nil
		case newPassword != "":
			if len(newPassword) < 4 || len(newPassword) > 128 {
				return &noteEditError{http.StatusBadRequest, "password must be between 4 and 128 characters"}
			}
			content := newNote
			if !noteChanged {
				plaintext, err := app.DecryptNote(f.NoteBody, currentPassword)
				if err != nil {
					return &noteEditError{http.StatusBadRequest, "could not unseal the note"}
				}
				content = plaintext
			}
			return resealNote(f, content, newPassword)
		case noteChanged:
			sealed, err := app.EncryptNote(newNote, currentPassword)
			if err != nil {
				return err
			}
			f.NoteBody = sealed
		}
		return nil
	}

	// Open note: raw text unless a new password seals it.
	content := f.NoteBody
	if noteProvided {
		content = newNote
	}
	if len(content) > maxNoteBytes {
		return &noteEditError{http.StatusBadRequest, "note is too large (64 KB maximum)"}
	}
	if newPassword != "" {
		if len(newPassword) < 4 || len(newPassword) > 128 {
			return &noteEditError{http.StatusBadRequest, "password must be between 4 and 128 characters"}
		}
		if strings.TrimSpace(content) == "" {
			return &noteEditError{http.StatusBadRequest, "write something to share"}
		}
		return resealNote(f, content, newPassword)
	}
	f.NoteBody = content
	return nil
}

// resealNote encrypts content under a password and stores the new hash.
func resealNote(f *store.File, content, password string) error {
	sealed, err := app.EncryptNote(content, password)
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	f.NoteBody = sealed
	f.PasswordHash = &hash
	return nil
}