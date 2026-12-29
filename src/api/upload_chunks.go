package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"anesidora-go/src/app"
	"anesidora-go/src/auth"
	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
)

const telegramUploadTimeout = 10 * time.Minute

type uploadSession struct {
	ID             string            `json:"id"`
	UserID         int64             `json:"user_id"`
	UserName       string            `json:"user_name"`
	Name           string            `json:"name"`
	Original       string            `json:"original_name"`
	Description    string            `json:"description"`
	Password       string            `json:"password"`
	Expiration     string            `json:"expiration"`
	CustomHours    int               `json:"custom_hours"`
	CustomDatetime string            `json:"custom_datetime"`
	Visibility     string            `json:"visibility"`
	CustomLink     string            `json:"custom_link"`
	MimeType       string            `json:"mime_type"`
	TotalSize      int64             `json:"total_size"`
	TotalChunks    int               `json:"total_chunks"`
	Chunks         []store.FileChunk `json:"chunks"`
	CreatedAt      time.Time         `json:"created_at"`
	Dir            string            `json:"-"`
	mu             sync.Mutex        `json:"-"`
}

var (
	uploadMu       sync.Mutex
	uploadSessions = map[string]*uploadSession{}
)

func uploadBaseDir() string {
	if _, err := os.Stat("/tmp/opencode"); err == nil {
		return "/tmp/opencode"
	}
	return os.TempDir()
}

func newUploadID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func uploadDir(id string) string {
	return filepath.Join(uploadBaseDir(), "anesidora-upload-"+id)
}

func manifestPath(dir string) string {
	return filepath.Join(dir, "session.json")
}

func chunkPath(dir string, index int) string {
	return filepath.Join(dir, fmt.Sprintf("%06d.part", index))
}

func cleanupUploadSessions() {
	cutoff := time.Now().Add(-6 * time.Hour)
	uploadMu.Lock()
	for id, s := range uploadSessions {
		if s.CreatedAt.Before(cutoff) {
			_ = os.RemoveAll(s.Dir)
			delete(uploadSessions, id)
		}
	}
	uploadMu.Unlock()

	// Also remove stale sessions left behind by a restart or hot reload.
	entries, err := os.ReadDir(uploadBaseDir())
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "anesidora-upload-") {
			continue
		}
		info, err := e.Info()
		if err == nil && info.ModTime().Before(cutoff) {
			_ = os.RemoveAll(filepath.Join(uploadBaseDir(), e.Name()))
		}
	}
}

func getUploadSession(id string) (*uploadSession, bool) {
	if id == "" || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		return nil, false
	}
	uploadMu.Lock()
	if s, ok := uploadSessions[id]; ok {
		uploadMu.Unlock()
		return s, true
	}
	uploadMu.Unlock()

	// Recover a session staged before a restart / hot reload.
	dir := uploadDir(id)
	data, err := os.ReadFile(manifestPath(dir))
	if err != nil {
		return nil, false
	}
	var s uploadSession
	if err := json.Unmarshal(data, &s); err != nil || s.ID != id {
		return nil, false
	}
	s.Dir = dir
	uploadMu.Lock()
	uploadSessions[id] = &s
	uploadMu.Unlock()
	return &s, true
}

func putUploadSession(s *uploadSession) {
	uploadMu.Lock()
	uploadSessions[s.ID] = s
	uploadMu.Unlock()
}

func saveManifest(s *uploadSession) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := manifestPath(s.Dir) + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, manifestPath(s.Dir))
}

func deleteUploadSession(id string) {
	uploadMu.Lock()
	s, ok := uploadSessions[id]
	if ok {
		delete(uploadSessions, id)
	}
	uploadMu.Unlock()
	if ok {
		_ = os.RemoveAll(s.Dir)
	} else {
		_ = os.RemoveAll(uploadDir(id))
	}
}

func (s *uploadSession) hasChunk(index int) bool {
	for _, c := range s.Chunks {
		if c.Index == index && c.FileID != "" {
			return true
		}
	}
	return false
}

// handleChunkedUploadParsed receives one chunk of a multi-part browser upload.
// The multipart form has already been parsed by handleUpload. Each chunk is sent
// to Telegram immediately (with a detached context), so no single HTTP request
// has to wait for the whole file to be relayed to the vault.
func handleChunkedUploadParsed(a *app.App, r *constellation.Request, w constellation.Response, user store.User) {
	cleanupUploadSessions()

	chunkSize := a.Cfg.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 20 << 20
	}

	req := (*http.Request)(r)
	uploadID := strings.TrimSpace(req.FormValue("upload_id"))
	chunkIndex := asInt(req.FormValue("chunk_index"))
	totalChunks := asInt(req.FormValue("total_chunks"))
	if totalChunks < 1 || totalChunks > 5000 {
		writeError(w, http.StatusBadRequest, "invalid chunk count")
		return
	}
	if chunkIndex < 0 || chunkIndex >= totalChunks {
		writeError(w, http.StatusBadRequest, "invalid chunk index")
		return
	}
	totalSize := int64(asInt(req.FormValue("total_size")))
	if totalSize <= 0 || totalSize > a.Cfg.MaxUpload {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("files must be between 1 byte and %s", app.FormatBytes(a.Cfg.MaxUpload)))
		return
	}

	file, header, err := req.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file chunk")
		return
	}
	defer file.Close()

	var sess *uploadSession
	if uploadID == "" {
		id, err := newUploadID()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not start upload")
			return
		}
		dir := uploadDir(id)
		if err := os.MkdirAll(dir, 0700); err != nil {
			writeError(w, http.StatusInternalServerError, "could not start upload")
			return
		}
		original := app.SafeFilename(req.FormValue("original_name"))
		if original == "" {
			original = app.SafeFilename(header.Filename)
		}
		name := strings.TrimSpace(req.FormValue("name"))
		if name == "" {
			name = strings.TrimSuffix(original, filepath.Ext(original))
		}
		name = app.SafeFilename(name)
		if len(name) > 255 {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusBadRequest, "title is too long")
			return
		}
		if filepath.Ext(name) == "" {
			if ext := filepath.Ext(original); ext != "" {
				name += ext
			}
		}
		description := strings.TrimSpace(req.FormValue("description"))
		if len(description) > 2000 {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusBadRequest, "description must be at most 2000 characters")
			return
		}
		password := req.FormValue("password")
		if len(password) > 0 && (len(password) < 4 || len(password) > 128) {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusBadRequest, "password must be between 4 and 128 characters")
			return
		}
		customHours := 0
		if raw := req.FormValue("custom_hours"); raw != "" {
			_, _ = fmt.Sscanf(raw, "%d", &customHours)
		}
		customDatetime := strings.TrimSpace(req.FormValue("custom_datetime"))
		visibility := strings.TrimSpace(req.FormValue("visibility"))
		if visibility == "" {
			visibility = "public"
		}
		if visibility != "public" && visibility != "private" {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusBadRequest, "visibility must be public or private")
			return
		}
		customLink, err := app.CleanSlug(req.FormValue("custom_link"))
		if err != nil {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if customLink != "" && slugTaken(a, customLink) {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusConflict, "that custom link is already taken; pick another or leave it blank for a random link")
			return
		}
		mimeType := header.Header.Get("Content-Type")
		if mimeType == "" || mimeType == "application/octet-stream" {
			mimeType = mimeTypeByExt(filepath.Ext(original))
		}
		sess = &uploadSession{
			ID: id, UserID: user.ID, UserName: user.DisplayName,
			Name: name, Original: original, Description: description,
			Password: password, Expiration: req.FormValue("expiration"),
			CustomHours: customHours, CustomDatetime: customDatetime, Visibility: visibility, MimeType: mimeType,
			CustomLink: customLink,
			TotalSize:  totalSize, TotalChunks: totalChunks,
			Chunks: []store.FileChunk{}, CreatedAt: time.Now(), Dir: dir,
		}
		if err := saveManifest(sess); err != nil {
			_ = os.RemoveAll(dir)
			writeError(w, http.StatusInternalServerError, "could not start upload")
			return
		}
		putUploadSession(sess)
		uploadID = id
	} else {
		var ok bool
		sess, ok = getUploadSession(uploadID)
		if !ok {
			writeError(w, http.StatusBadRequest, "upload session expired or not found; please retry")
			return
		}
		if sess.UserID != user.ID {
			writeError(w, http.StatusForbidden, "upload session does not belong to you")
			return
		}
		if sess.TotalChunks != totalChunks || sess.TotalSize != totalSize {
			writeError(w, http.StatusBadRequest, "chunk metadata mismatch")
			return
		}
	}

	// Serialize per session so a retried chunk waits for an in-flight upload
	// instead of sending the same document to Telegram twice.
	sess.mu.Lock()
	defer sess.mu.Unlock()

	if !sess.hasChunk(chunkIndex) {
		// Stage the chunk on disk so a Telegram failure can be retried.
		dstPath := chunkPath(sess.Dir, chunkIndex)
		dst, err := os.Create(dstPath)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not store upload chunk")
			return
		}
		n, copyErr := io.Copy(dst, file)
		closeErr := dst.Close()
		if copyErr != nil || closeErr != nil {
			_ = os.Remove(dstPath)
			writeError(w, http.StatusInternalServerError, "could not store upload chunk")
			return
		}
		if n <= 0 || n > chunkSize {
			_ = os.Remove(dstPath)
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("chunk size invalid (max %s)", app.FormatBytes(chunkSize)))
			return
		}

		fileID, err := sendOneChunk(context.Background(), a, sess, chunkIndex, dstPath, n)
		if err != nil {
			log.Printf("telegram chunk %d/%d upload failed for %s: %v", chunkIndex+1, sess.TotalChunks, sess.ID, err)
			writeError(w, http.StatusBadGateway, "the vault could not accept this chunk; please retry")
			return
		}
		partName := sess.Original
		if sess.TotalChunks > 1 {
			partName = fmt.Sprintf("%s.part%03d", sess.Original, chunkIndex+1)
		}
		sess.Chunks = append(sess.Chunks, store.FileChunk{
			Index: chunkIndex, FileID: fileID, Size: n, Name: partName,
		})
		if err := saveManifest(sess); err != nil {
			log.Printf("save upload manifest %s: %v", sess.ID, err)
			writeError(w, http.StatusInternalServerError, "could not record upload chunk")
			return
		}
		// Chunk is now safely in Telegram; local copy is no longer needed.
		_ = os.Remove(dstPath)
	}

	if len(sess.Chunks) < sess.TotalChunks {
		writeJSON(w, http.StatusOK, map[string]any{
			"success":     true,
			"chunked":     true,
			"upload_id":   sess.ID,
			"received":    len(sess.Chunks),
			"total":       sess.TotalChunks,
			"chunk_index": chunkIndex,
		})
		return
	}

	// All chunks are in Telegram: just write metadata, no long-running Telegram work.
	if err := finalizeChunkedUpload(a, r, w, sess); err != nil {
		log.Printf("finalize chunked upload %s: %v", sess.ID, err)
	}
}

func sendOneChunk(ctx context.Context, a *app.App, sess *uploadSession, index int, path string, size int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	partName := sess.Original
	caption := fmt.Sprintf("Anesidora gift: %s", sess.Name)
	if sess.TotalChunks > 1 {
		partName = fmt.Sprintf("%s.part%03d", sess.Original, index+1)
		caption = fmt.Sprintf("Anesidora gift: %s (chunk %d/%d)", sess.Name, index+1, sess.TotalChunks)
	}
	uploadCtx, cancel := context.WithTimeout(ctx, telegramUploadTimeout)
	defer cancel()
	return a.TG.SendDocument(uploadCtx, partName, caption, io.LimitReader(f, size))
}

func finalizeChunkedUpload(a *app.App, r *constellation.Request, w constellation.Response, sess *uploadSession) error {
	defer deleteUploadSession(sess.ID)

	chunks := make([]store.FileChunk, sess.TotalChunks)
	var actualSize int64
	for _, c := range sess.Chunks {
		if c.Index < 0 || c.Index >= sess.TotalChunks || c.FileID == "" {
			writeError(w, http.StatusBadRequest, "missing upload chunk; please retry")
			return fmt.Errorf("missing chunk %d", c.Index)
		}
		chunks[c.Index] = c
		actualSize += c.Size
	}
	for i, c := range chunks {
		if c.FileID == "" {
			writeError(w, http.StatusBadRequest, "missing upload chunk; please retry")
			return fmt.Errorf("missing chunk %d", i)
		}
	}
	if actualSize <= 0 || actualSize > a.Cfg.MaxUpload {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("files must be between 1 byte and %s", app.FormatBytes(a.Cfg.MaxUpload)))
		return fmt.Errorf("assembled size %d out of range", actualSize)
	}
	if sess.TotalSize != actualSize {
		writeError(w, http.StatusBadRequest, "uploaded size does not match file size")
		return fmt.Errorf("size mismatch reported=%d actual=%d", sess.TotalSize, actualSize)
	}
	expiresAt, err := app.ExpirationFromPreset(sess.Expiration, sess.CustomHours, sess.CustomDatetime)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return err
	}
	chunkJSON, err := json.Marshal(chunks)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not record file chunks")
		return err
	}

	var passwordHash *string
	if sess.Password != "" {
		hash, err := auth.HashPassword(sess.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not protect gift")
			return err
		}
		passwordHash = &hash
	}

	isPublic, err := parseVisibility(sess.Visibility)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return err
	}
	record := store.File{
		UserID:       &sess.UserID,
		UploaderName: sess.UserName,
		Name:         sess.Name,
		OriginalName: sess.Original,
		Description:  sess.Description,
		FileChunk:    string(chunkJSON),
		Kind:         "file",
		PasswordHash: passwordHash,
		ExpiresAt:    expiresAt,
		SizeBytes:    actualSize,
		MimeType:     sess.MimeType,
		IsPublic:     isPublic,
	}
	return saveFileRecord(a, r, w, record, sess.CustomLink)
}

// slugTaken reports whether a custom link is already in use. DB errors are
// logged and treated as "free": the unique index at insert time stays the
// final source of truth.
func slugTaken(a *app.App, slug string) bool {
	_, err := a.DB.FileByPublicURL(slug)
	if err == nil {
		return true
	}
	if !errors.Is(err, store.ErrNotFound) {
		log.Printf("check slug %s: %v", slug, err)
	}
	return false
}

// saveFileRecord allocates a share link and persists gift metadata. A non-empty
// customSlug is used as-is (a taken slug fails with 409); an empty one falls
// back to a randomly generated, unguessable id.
func saveFileRecord(a *app.App, r *constellation.Request, w constellation.Response, record store.File, customSlug string) error {
	if customSlug != "" {
		record.PublicURL = customSlug
		if _, err := a.DB.CreateFile(record); err != nil {
			if isUniqueViolation(err) {
				writeError(w, http.StatusConflict, "that custom link is already taken; pick another or leave it blank for a random link")
				return err
			}
			log.Printf("create file record: %v", err)
			writeError(w, http.StatusInternalServerError, "could not save gift metadata")
			return err
		}
		respondGiftSaved(r, w, customSlug, record)
		return nil
	}
	for attempt := 0; attempt < 5; attempt++ {
		publicID, err := app.PublicID()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create share link")
			return err
		}
		record.PublicURL = publicID
		_, err = a.DB.CreateFile(record)
		if err == nil {
			respondGiftSaved(r, w, publicID, record)
			return nil
		}
		if !isUniqueViolation(err) {
			log.Printf("create file record: %v", err)
			writeError(w, http.StatusInternalServerError, "could not save gift metadata")
			return err
		}
	}
	err := errors.New("could not allocate a share link")
	writeError(w, http.StatusInternalServerError, err.Error())
	return err
}

func respondGiftSaved(r *constellation.Request, w constellation.Response, publicID string, record store.File) {
	redirect := "/gift/" + publicID
	redirectOrJSON(r, w, redirect, map[string]any{
		"success":  true,
		"message":  "Your gift is wrapped and ready to share.",
		"redirect": redirect,
		"id":       publicID,
		"file":     record.Public(),
	})
}
