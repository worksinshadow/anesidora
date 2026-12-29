package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

func apiHealth(a *app.App) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"name":     "Anesidora",
			"storage":  map[string]bool{"telegram": a.TG.Ready()},
			"database": string(a.DB.Dialect),
		})
	}
}

func apiTopFiles(a *app.App) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		files, err := a.DB.PublicFiles(8, "downloads")
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, decorate(a, files))
	}
}

func apiPublicFiles(a *app.App) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		files, err := a.DB.PublicFiles(24, "created_at")
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, decorate(a, files))
	}
}

func apiSearchFiles(a *app.App) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		query := strings.TrimSpace(pathValue(r, "query"))
		if query == "" {
			query = strings.TrimSpace((*http.Request)(r).URL.Query().Get("q"))
		}
		if query == "" {
			writeJSON(w, http.StatusOK, []fileJSON{})
			return
		}
		if len(query) > 100 {
			query = query[:100]
		}
		files, err := a.DB.SearchFiles(query, 24)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, decorate(a, files))
	}
}

func apiFileInfo(a *app.App) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		f, ok := lookupGift(a, r, w)
		if !ok {
			return
		}
		decorated := decorate(a, []store.File{f})
		if f.PasswordHash != nil && *f.PasswordHash != "" {
			writeJSON(w, http.StatusOK, map[string]any{
				"id":         f.PublicURL,
				"file":       f.Name,
				"secured":    true,
				"expiration": f.ExpiresAt,
				"uploader":   f.UploaderName,
				"user":       decorated[0].User,
			})
			return
		}
		writeJSON(w, http.StatusOK, decorated[0])
	}
}

func apiUnlockFile(a *app.App) constellation.HandlerApi {
	return throttle(a, 30, time.Minute, func(r *constellation.Request, w constellation.Response) {
		f, ok := lookupGift(a, r, w)
		if !ok {
			return
		}
		password := ""
		if f.Sealed() {
			payload, err := decodeFormOrJSON(r)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid request body")
				return
			}
			password = asString(payload["password"])
			if !auth.VerifyPassword(password, *f.PasswordHash) {
				writeError(w, http.StatusUnauthorized, "invalid password")
				return
			}
		}
		item := decorate(a, []store.File{f})[0]
		// The note body is only attached after the password check above passed:
		// DecryptNote is a no-op for open notes and fails for a wrong password.
		if f.IsNote() {
			if body, err := app.DecryptNote(f.NoteBody, password); err == nil {
				item.NoteBody = body
			}
		}
		writeJSON(w, http.StatusOK, item)
	})
}

func apiDownload(a *app.App) constellation.HandlerApi {
	return throttle(a, 40, time.Minute, func(r *constellation.Request, w constellation.Response) {
		f, ok := lookupGift(a, r, w)
		if !ok {
			return
		}
		if f.PasswordHash != nil && *f.PasswordHash != "" {
			payload, err := decodeFormOrJSON(r)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid request body")
				return
			}
			if !auth.VerifyPassword(asString(payload["password"]), *f.PasswordHash) {
				writeError(w, http.StatusUnauthorized, "invalid password")
				return
			}
		}
		chunks, err := f.Chunks()
		if err != nil || len(chunks) == 0 {
			writeError(w, http.StatusInternalServerError, "file storage record is invalid")
			return
		}
		if err := a.DB.IncrementDownload(f.ID); err != nil {
			log.Printf("increment download for %s: %v", f.PublicURL, err)
		}
		// Allow enough time for reassembling multiple chunks.
		ctx, cancel := context.WithTimeout((*http.Request)(r).Context(), 10*time.Minute)
		defer cancel()
		if err := a.TG.StreamChunks(ctx, w, chunks, f.OriginalName, f.MimeType, f.SizeBytes); err != nil {
			log.Printf("telegram stream for %s: %v", f.PublicURL, err)
		}
	})
}

func apiUpload(a *app.App) constellation.HandlerApi {
	return throttle(a, 12, 10*time.Minute, func(r *constellation.Request, w constellation.Response) {
		user, ok := auth.CurrentUser(r, a.DB)
		if !ok {
			// Programmatic uploads (fetch/XHR) get a 401; a plain browser form
			// navigation is sent back to the sign-in page instead.
			if wantsJSON(r) || (*http.Request)(r).Header.Get("Sec-Fetch-Mode") != "navigate" {
				writeError(w, http.StatusUnauthorized, "please sign in to send a gift")
				return
			}
			http.Redirect(w, (*http.Request)(r), "/login?next=/upload", http.StatusSeeOther)
			return
		}
		handleUpload(a, r, w, user)
	})
}

func handleUpload(a *app.App, r *constellation.Request, w constellation.Response, user store.User) {
	if !a.TG.Ready() {
		writeError(w, http.StatusServiceUnavailable, "Telegram storage is not configured")
		return
	}

	chunkSize := a.Cfg.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 20 << 20
	}

	// Each HTTP request carries at most one 20MB chunk (+ form overhead), so the
	// server never needs to accept the whole file in a single body. The browser
	// splits large files client-side (see public/app.js).
	r.Body = http.MaxBytesReader(w, r.Body, chunkSize+(4<<20))
	if err := (*http.Request)(r).ParseMultipartForm(8 << 20); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("upload chunk too large; max %s per request. Large files are split into 20MB chunks automatically.", app.FormatBytes(chunkSize)))
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	// Chunked browser upload: client sends the file as sequential 20MB parts.
	if (*http.Request)(r).FormValue("total_chunks") != "" {
		handleChunkedUploadParsed(a, r, w, user)
		return
	}

	original := app.SafeFilename((*http.Request)(r).FormValue("original_name"))
	file, header, err := (*http.Request)(r).FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "please choose a file to send")
		return
	}
	defer file.Close()

	if original == "" {
		original = app.SafeFilename(header.Filename)
	}
	if header.Size <= 0 || header.Size > a.Cfg.MaxUpload {
		writeError(w, http.StatusRequestEntityTooLarge,
			fmt.Sprintf("files must be between 1 byte and %s", app.FormatBytes(a.Cfg.MaxUpload)))
		return
	}
	if ext := filepath.Ext(original); ext != "" {
		mimeType := header.Header.Get("Content-Type")
		if mimeType == "" || mimeType == "application/octet-stream" {
			mimeType = mimeTypeByExt(ext)
		}
		header.Header.Set("Content-Type", mimeType)
	} else {
		header.Header.Set("Content-Type", "application/octet-stream")
	}

	name := strings.TrimSpace((*http.Request)(r).FormValue("name"))
	if name == "" {
		name = strings.TrimSuffix(original, filepath.Ext(original))
	}
	name = app.SafeFilename(name)
	if len(name) > 255 {
		writeError(w, http.StatusBadRequest, "title is too long")
		return
	}
	if filepath.Ext(name) == "" {
		if ext := filepath.Ext(original); ext != "" {
			name += ext
		}
	}

	description := strings.TrimSpace((*http.Request)(r).FormValue("description"))
	if len(description) > 2000 {
		writeError(w, http.StatusBadRequest, "description must be at most 2000 characters")
		return
	}
	password := (*http.Request)(r).FormValue("password")
	if len(password) > 0 && (len(password) < 4 || len(password) > 128) {
		writeError(w, http.StatusBadRequest, "password must be between 4 and 128 characters")
		return
	}
	customHours := 0
	if raw := (*http.Request)(r).FormValue("custom_hours"); raw != "" {
		_, _ = fmt.Sscanf(raw, "%d", &customHours)
	}
	customDatetime := strings.TrimSpace((*http.Request)(r).FormValue("custom_datetime"))
	expiresAt, err := app.ExpirationFromPreset((*http.Request)(r).FormValue("expiration"), customHours, customDatetime)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	isPublic, err := parseVisibility((*http.Request)(r).FormValue("visibility"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	customLink, err := app.CleanSlug((*http.Request)(r).FormValue("custom_link"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Check before touching Telegram so a taken slug cannot orphan vault files.
	if customLink != "" && slugTaken(a, customLink) {
		writeError(w, http.StatusConflict, "that custom link is already taken; pick another or leave it blank for a random link")
		return
	}

	// Upload to Telegram in 20MB chunks (Telegram Bot API file limit is 50MB, but we keep margin).
	chunks, err := uploadChunks(context.Background(), a, original, name, file, header.Size)
	if err != nil {
		log.Printf("telegram chunk upload failed: %v", err)
		writeError(w, http.StatusBadGateway, "the vault could not accept this file; please try again")
		return
	}
	chunkJSON, err := json.Marshal(chunks)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not record file chunks")
		return
	}

	var passwordHash *string
	if password != "" {
		hash, err := auth.HashPassword(password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not protect gift")
			return
		}
		passwordHash = &hash
	}

	userID := user.ID
	record := store.File{
		UserID:       &userID,
		UploaderName: user.DisplayName,
		Name:         name,
		OriginalName: original,
		Description:  description,
		FileChunk:    string(chunkJSON),
		Kind:         "file",
		PasswordHash: passwordHash,
		ExpiresAt:    expiresAt,
		SizeBytes:    header.Size,
		MimeType:     header.Header.Get("Content-Type"),
		IsPublic:     isPublic,
	}
	_ = saveFileRecord(a, r, w, record, customLink)
}

// uploadChunks splits the source into chunkSize pieces and uploads each to Telegram.
// A 40MB file with a 20MB chunk size produces 2 uploads, matching the JSONB chunk plan.
func uploadChunks(ctx context.Context, a *app.App, originalName, title string, src io.Reader, totalSize int64) ([]store.FileChunk, error) {
	chunkSize := a.Cfg.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 20 << 20
	}
	chunkCount := int((totalSize + chunkSize - 1) / chunkSize)
	if chunkCount < 1 {
		chunkCount = 1
	}

	chunks := make([]store.FileChunk, 0, chunkCount)
	remaining := totalSize
	for i := 0; i < chunkCount; i++ {
		n := chunkSize
		if remaining < n {
			n = remaining
		}
		partName := originalName
		caption := fmt.Sprintf("Anesidora gift: %s", title)
		if chunkCount > 1 {
			partName = fmt.Sprintf("%s.part%03d", originalName, i+1)
			caption = fmt.Sprintf("Anesidora gift: %s (chunk %d/%d)", title, i+1, chunkCount)
		}

		uploadCtx, cancel := context.WithTimeout(ctx, telegramUploadTimeout)
		fileID, err := a.TG.SendDocument(uploadCtx, partName, caption, io.LimitReader(src, n))
		cancel()
		if err != nil {
			return nil, err
		}
		chunks = append(chunks, store.FileChunk{Index: i, FileID: fileID, Size: n, Name: partName})
		remaining -= n
	}
	if remaining != 0 {
		return nil, fmt.Errorf("chunking mismatch: %d bytes remaining", remaining)
	}
	return chunks, nil
}

func apiRegister(a *app.App) constellation.HandlerApi {
	return throttle(a, 10, 10*time.Minute, func(r *constellation.Request, w constellation.Response) {
		payload, err := decodeFormOrJSON(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if current, ok := auth.CurrentUser(r, a.DB); ok {
			if wantsJSON(r) || (*http.Request)(r).Header.Get("Sec-Fetch-Mode") != "navigate" {
				writeError(w, http.StatusConflict, "you are already signed in")
				return
			}
			http.Redirect(w, (*http.Request)(r), redirectTarget(r, payload, "/u/"+current.Username), http.StatusSeeOther)
			return
		}
		username := asString(payload["username"])
		if username == "" {
			username = asString(payload["name"])
		}
		displayName := asString(payload["display_name"])
		if displayName == "" {
			displayName = username
		}
		password := asString(payload["password"])
		confirmation := asString(payload["password_confirmation"])

		if !usernamePattern.MatchString(username) {
			writeError(w, http.StatusBadRequest, "username must be 3-32 letters, numbers, or underscores")
			return
		}
		if len(displayName) > 80 {
			writeError(w, http.StatusBadRequest, "display name is too long")
			return
		}
		if len(password) < 8 || len(password) > 128 {
			writeError(w, http.StatusBadRequest, "password must be at least 8 characters")
			return
		}
		if confirmation != "" && confirmation != password {
			writeError(w, http.StatusBadRequest, "passwords do not match")
			return
		}
		if _, err := a.DB.UserByUsername(username); err == nil {
			writeError(w, http.StatusConflict, "that username is already taken")
			return
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create account")
			return
		}
		user, err := a.DB.CreateUser(username, displayName, hash)
		if err != nil {
			if isUniqueViolation(err) {
				writeError(w, http.StatusConflict, "that username is already taken")
				return
			}
			log.Printf("create user: %v", err)
			writeError(w, http.StatusInternalServerError, "could not create account")
			return
		}
		if err := auth.StartSession(r, w, a.DB, user.ID); err != nil {
			writeError(w, http.StatusInternalServerError, "could not start session")
			return
		}
		redirect := redirectTarget(r, payload, "/u/"+user.Username)
		redirectOrJSON(r, w, redirect, map[string]any{
			"success":  true,
			"message":  "Welcome to Anesidora.",
			"user":     user.Info(),
			"redirect": redirect,
		})
	})
}

func apiLogin(a *app.App) constellation.HandlerApi {
	return throttle(a, 20, 10*time.Minute, func(r *constellation.Request, w constellation.Response) {
		payload, err := decodeFormOrJSON(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if current, ok := auth.CurrentUser(r, a.DB); ok {
			if wantsJSON(r) || (*http.Request)(r).Header.Get("Sec-Fetch-Mode") != "navigate" {
				writeError(w, http.StatusConflict, "you are already signed in")
				return
			}
			http.Redirect(w, (*http.Request)(r), redirectTarget(r, payload, "/u/"+current.Username), http.StatusSeeOther)
			return
		}
		username := asString(payload["username"])
		password := asString(payload["password"])
		user, err := a.DB.UserByUsername(username)
		if err != nil || !auth.VerifyPassword(password, user.PasswordHash) {
			writeError(w, http.StatusUnauthorized, "username or password is incorrect")
			return
		}
		if err := auth.StartSession(r, w, a.DB, user.ID); err != nil {
			writeError(w, http.StatusInternalServerError, "could not start session")
			return
		}
		redirect := redirectTarget(r, payload, "/u/"+user.Username)
		redirectOrJSON(r, w, redirect, map[string]any{
			"success":  true,
			"message":  "Welcome back.",
			"user":     user.Info(),
			"redirect": redirect,
		})
	})
}

func apiLogout(a *app.App) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		auth.EndSession(r, w, a.DB)
		if wantsJSON(r) {
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Signed out"})
			return
		}
		http.Redirect(w, (*http.Request)(r), "/", http.StatusSeeOther)
	}
}

func apiDeleteFile(a *app.App) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		user, ok := auth.CurrentUser(r, a.DB)
		if !ok {
			if wantsJSON(r) || (*http.Request)(r).Header.Get("Sec-Fetch-Mode") != "navigate" {
				writeError(w, http.StatusUnauthorized, "please sign in first")
				return
			}
			http.Redirect(w, (*http.Request)(r), "/login?next="+(*http.Request)(r).URL.Path, http.StatusSeeOther)
			return
		}
		id := strings.TrimSpace(pathValue(r, "id"))
		f, err := a.DB.FileByPublicURL(id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusNotFound, "gift not found")
			} else {
				log.Printf("delete lookup %s: %v", id, err)
				writeError(w, http.StatusInternalServerError, "could not delete gift")
			}
			return
		}
		if f.UserID == nil || *f.UserID != user.ID {
			writeError(w, http.StatusForbidden, "you do not own this gift")
			return
		}
		if err := a.DB.DeleteFile(f.ID, user.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusNotFound, "gift not found")
				return
			}
			log.Printf("delete file %s (db id %d): %v", id, f.ID, err)
			writeError(w, http.StatusInternalServerError, "could not delete gift")
			return
		}
		target := "/u/" + user.Username
		if wantsJSON(r) || (*http.Request)(r).Header.Get("Sec-Fetch-Mode") != "navigate" {
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "redirect": target})
			return
		}
		http.Redirect(w, (*http.Request)(r), target, http.StatusSeeOther)
	}
}

func apiEditFile(a *app.App) constellation.HandlerApi {
	return func(r *constellation.Request, w constellation.Response) {
		user, ok := auth.CurrentUser(r, a.DB)
		if !ok {
			if wantsJSON(r) || (*http.Request)(r).Header.Get("Sec-Fetch-Mode") != "navigate" {
				writeError(w, http.StatusUnauthorized, "please sign in first")
				return
			}
			http.Redirect(w, (*http.Request)(r), "/login?next="+(*http.Request)(r).URL.Path, http.StatusSeeOther)
			return
		}
		id := strings.TrimSpace(pathValue(r, "id"))
		f, err := a.DB.FileByPublicURL(id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusNotFound, "gift not found")
				return
			}
			log.Printf("edit lookup %s: %v", id, err)
			writeError(w, http.StatusInternalServerError, "could not load gift")
			return
		}
		if f.UserID == nil || *f.UserID != user.ID {
			writeError(w, http.StatusForbidden, "you do not own this gift")
			return
		}

		payload, err := decodeFormOrJSON(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		name := asString(payload["name"])
		if name == "" {
			writeError(w, http.StatusBadRequest, "title is required")
			return
		}
		if len(name) > 255 {
			writeError(w, http.StatusBadRequest, "title is too long")
			return
		}

		description := asString(payload["description"])
		if len(description) > 2000 {
			writeError(w, http.StatusBadRequest, "description must be at most 2000 characters")
			return
		}

		isPublic, err := parseVisibility(asString(payload["visibility"]))
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		var expiresAt *time.Time
		if exp := asString(payload["expiration"]); exp != "" {
			customHours := asInt(payload["custom_hours"])
			customDatetime := asString(payload["custom_datetime"])
			expiresAt, err = app.ExpirationFromPreset(exp, customHours, customDatetime)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
		} else {
			expiresAt = f.ExpiresAt
		}

		if f.IsNote() {
			// Sealed notes need the current password for any content or
			// protection change; open notes store raw text.
			if err := applyNoteEdits(&f, payload); err != nil {
				var noteEditErr *noteEditError
				if errors.As(err, &noteEditErr) {
					writeError(w, noteEditErr.status, noteEditErr.message)
					return
				}
				log.Printf("note edit %s: %v", id, err)
				writeError(w, http.StatusInternalServerError, "could not save changes")
				return
			}
		} else {
			var passwordHash *string
			if password := asString(payload["password"]); password != "" {
				if len(password) < 4 || len(password) > 128 {
					writeError(w, http.StatusBadRequest, "password must be between 4 and 128 characters")
					return
				}
				hash, err := auth.HashPassword(password)
				if err != nil {
					writeError(w, http.StatusInternalServerError, "could not protect gift")
					return
				}
				passwordHash = &hash
			} else {
				passwordHash = f.PasswordHash
			}
			f.PasswordHash = passwordHash
		}

		f.Name = name
		f.Description = description
		f.IsPublic = isPublic
		f.ExpiresAt = expiresAt

		if err := a.DB.UpdateFile(f); err != nil {
			log.Printf("update file %s (db id %d): %v", id, f.ID, err)
			writeError(w, http.StatusInternalServerError, "could not save changes")
			return
		}

		if wantsJSON(r) {
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "redirect": "/gift/" + id})
			return
		}
		http.Redirect(w, (*http.Request)(r), "/gift/"+id, http.StatusSeeOther)
	}
}

func lookupGift(a *app.App, r *constellation.Request, w constellation.Response) (store.File, bool) {
	id := strings.TrimSpace(pathValue(r, "id"))
	f, err := a.DB.FileByPublicURL(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "gift not found")
		} else {
			log.Printf("lookup gift %s: %v", id, err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return store.File{}, false
	}
	if f.Expired() {
		writeError(w, http.StatusForbidden, "this gift has expired")
		return store.File{}, false
	}
	return f, true
}

func writeStoreError(w constellation.Response, err error) {
	log.Printf("store error: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") || strings.Contains(msg, "duplicate key")
}

func parseVisibility(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "public":
		return true, nil
	case "private", "unlisted", "link", "link-only":
		return false, nil
	default:
		return false, errors.New("visibility must be public or private")
	}
}

func mimeTypeByExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	case ".zip":
		return "application/zip"
	case ".txt", ".md":
		return "text/plain; charset=utf-8"
	case ".json":
		return "application/json"
	default:
		return "application/octet-stream"
	}
}
