package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/db"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrExpired         = errors.New("this gift has expired")
	ErrInvalidPassword = errors.New("invalid password")
	ErrUnauthorized    = errors.New("unauthorized")
)

// FileChunk is one Telegram document part of a chunked gift.
type FileChunk struct {
	Index  int    `json:"index"`
	FileID string `json:"file_id"`
	Size   int64  `json:"size"`
	Name   string `json:"name,omitempty"`
}

// User is a registered account that can own gifts and maintain a profile.
type User struct {
	ID           int64     `constellation:"pk,auto"`
	Username     string    `constellation:"varchar(60),unique,not null"`
	DisplayName  string    `constellation:"varchar(120),not null"`
	PasswordHash string    `constellation:"text,not null"`
	CreatedAt    time.Time `constellation:"default:CURRENT_TIMESTAMP"`
}

func (User) TableName() string { return "tbl_users" }

// File is a "gift": metadata in Postgres, bytes in Telegram (chunked).
// A gift is either a file (Kind "file", bytes in Telegram chunks) or a text
// note (Kind "note", content in NoteBody — raw text, or an AES-GCM blob when
// sealed with a password).
type File struct {
	ID           int64      `constellation:"pk,auto"`
	UserID       *int64     `constellation:"null,index"`
	UploaderName string     `constellation:"varchar(120),not null"`
	Name         string     `constellation:"varchar(255),not null"`
	OriginalName string     `constellation:"varchar(255),not null"`
	Description  string     `constellation:"text"`
	FileChunk    string     `constellation:"type:jsonb,not null"` // JSON array of FileChunk
	Kind         string     `constellation:"varchar(16),not null,default:file"`
	NoteBody     string     `constellation:"text,not null"`
	PublicURL    string     `constellation:"varchar(32),unique,not null,index"`
	PasswordHash *string    `constellation:"text,null"`
	ExpiresAt    *time.Time `constellation:"null"`
	SizeBytes    int64      `constellation:"default:0"`
	MimeType     string     `constellation:"varchar(120)"`
	Downloads    int64      `constellation:"default:0"`
	IsPublic     bool       `constellation:"default:true"`
	CreatedAt    time.Time  `constellation:"default:CURRENT_TIMESTAMP"`
}

func (File) TableName() string { return "tbl_files" }

// Session keeps authenticated browser sessions server-side.
type Session struct {
	Token     string    `constellation:"varchar(64),pk,not null"`
	UserID    int64     `constellation:"not null,index"`
	ExpiresAt time.Time `constellation:"not null"`
	CreatedAt time.Time `constellation:"default:CURRENT_TIMESTAMP"`
}

func (Session) TableName() string { return "tbl_sessions" }

// PublicFile is the safe, JSON-friendly projection of a gift. NoteBody is only
// ever filled in after a successful password check; listings and locked
// responses always leave it empty.
type PublicFile struct {
	ID           int64      `json:"id"`
	File         string     `json:"file"`
	OriginalName string     `json:"original_name"`
	Description  string     `json:"description"`
	Kind         string     `json:"kind"`
	IsNote       bool       `json:"is_note"`
	NoteBody     string     `json:"note_body,omitempty"`
	PublicURL    string     `json:"public_url"`
	Uploader     string     `json:"uploader"`
	UserID       *int64     `json:"user_id"`
	Secured      bool       `json:"secured"`
	IsPublic     bool       `json:"is_public"`
	Expiration   *time.Time `json:"expiration"`
	Downloads    int64      `json:"downloads"`
	SizeBytes    int64      `json:"size_bytes"`
	MimeType     string     `json:"mime_type"`
	ChunkCount   int        `json:"chunk_count"`
	CreatedAt    time.Time  `json:"created_at"`
}

// UserInfo is the safe, JSON-friendly projection of an account.
type UserInfo struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"name"`
	CreatedAt   time.Time `json:"created_at"`
}

func (u User) Info() UserInfo {
	return UserInfo{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, CreatedAt: u.CreatedAt}
}

func (f File) Expired() bool {
	return f.ExpiresAt != nil && !f.ExpiresAt.After(time.Now())
}

// IsNote reports whether the gift is a text note rather than a file.
func (f File) IsNote() bool { return f.Kind == "note" }

// Sealed reports whether the gift currently requires a password.
func (f File) Sealed() bool { return f.PasswordHash != nil && *f.PasswordHash != "" }

func (f File) Chunks() ([]FileChunk, error) {
	if strings.TrimSpace(f.FileChunk) == "" {
		return nil, nil
	}
	var chunks []FileChunk
	if err := json.Unmarshal([]byte(f.FileChunk), &chunks); err != nil {
		return nil, fmt.Errorf("decode file chunks: %w", err)
	}
	return chunks, nil
}

func (f File) Public() PublicFile {
	chunks, _ := f.Chunks()
	return PublicFile{
		ID:           f.ID,
		File:         f.Name,
		OriginalName: f.OriginalName,
		Description:  f.Description,
		Kind:         f.Kind,
		IsNote:       f.IsNote(),
		PublicURL:    f.PublicURL,
		Uploader:     f.UploaderName,
		UserID:       f.UserID,
		Secured:      f.PasswordHash != nil && *f.PasswordHash != "",
		IsPublic:     f.IsPublic,
		Expiration:   f.ExpiresAt,
		Downloads:    f.Downloads,
		SizeBytes:    f.SizeBytes,
		MimeType:     f.MimeType,
		ChunkCount:   len(chunks),
		CreatedAt:    f.CreatedAt,
	}
}

// Store wraps the database connection and provides domain operations.
type Store struct {
	*db.DB
}

// Open connects to the configured database.
// SetDatabase is called so `constellation migrate` targets the same database.
func Open(dsn string) (*Store, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("database is not configured: set PGS_URL")
	}

	constellation.SetDatabase(dsn)
	conn, err := db.Open()
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	return &Store{DB: conn}, nil
}

func (s *Store) CreateUser(username, displayName, passwordHash string) (User, error) {
	user := User{Username: username, DisplayName: displayName, PasswordHash: passwordHash}
	err := db.Insert(s.DB, &user)
	return user, err
}

func (s *Store) UserByUsername(username string) (User, error) {
	return db.Select[User](s.DB).Where("username = ?", username).First()
}

func (s *Store) UserByID(id int64) (User, error) {
	return db.Select[User](s.DB).Where("id = ?", id).First()
}

func (s *Store) CreateSession(token string, userID int64, expiresAt time.Time) error {
	return db.Insert(s.DB, &Session{Token: token, UserID: userID, ExpiresAt: expiresAt})
}

func (s *Store) SessionUser(token string) (User, error) {
	if token == "" {
		return User{}, ErrUnauthorized
	}
	session, err := db.Select[Session](s.DB).Where("token = ?", token).First()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUnauthorized
		}
		return User{}, err
	}
	if session.ExpiresAt.Before(time.Now()) {
		_ = s.DeleteSession(token)
		return User{}, ErrUnauthorized
	}
	return s.UserByID(session.UserID)
}

func (s *Store) DeleteSession(token string) error {
	if token == "" {
		return nil
	}
	_, err := db.Delete[Session](s.DB).Where("token = ?", token).Exec()
	return err
}

func (s *Store) CreateFile(f File) (File, error) {
	err := db.Insert(s.DB, &f)
	return f, err
}

func (s *Store) FileByPublicURL(publicURL string) (File, error) {
	f, err := db.Select[File](s.DB).Where("public_url = ?", publicURL).First()
	if errors.Is(err, sql.ErrNoRows) {
		return File{}, ErrNotFound
	}
	return f, err
}

func (s *Store) FileByID(id int64) (File, error) {
	f, err := db.Select[File](s.DB).Where("id = ?", id).First()
	if errors.Is(err, sql.ErrNoRows) {
		return File{}, ErrNotFound
	}
	return f, err
}

// visibleClause restricts queries to public, unexpired gifts that are publicly listed.
const visibleClause = "is_public = TRUE AND password_hash IS NULL AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP)"

func (s *Store) PublicFiles(limit int, order string) ([]File, error) {
	if order != "downloads" {
		order = "created_at"
	}
	return db.Select[File](s.DB).
		Where(visibleClause).
		OrderBy(order + " DESC, id DESC").
		Limit(limit).
		All()
}

func (s *Store) SearchFiles(query string, limit int) ([]File, error) {
	pattern := "%" + escapeLike(query) + "%"
	op := "LIKE"
	if s.Dialect == "postgres" {
		op = "ILIKE"
	}
	clause := fmt.Sprintf("%s AND (name %s ? ESCAPE '\\' OR description %s ? ESCAPE '\\' OR original_name %s ? ESCAPE '\\')", visibleClause, op, op, op)
	return db.Select[File](s.DB).
		Where(clause, pattern, pattern, pattern).
		OrderBy("downloads DESC, created_at DESC").
		Limit(limit).
		All()
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return value
}

func (s *Store) FilesByUser(userID int64, isOwner bool) ([]File, error) {
	q := db.Select[File](s.DB).Where("user_id = ?", userID).OrderBy("created_at DESC, id DESC")
	if !isOwner {
		// Non-owners only see public, unexpired files
		q = q.Where("is_public = TRUE AND password_hash IS NULL AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP)")
	}
	// Owners see all their files (including private, password-protected, and expired)
	return q.All()
}

func (s *Store) IncrementDownload(id int64) error {
	query := "UPDATE tbl_files SET downloads = downloads + 1 WHERE id = " + db.Placeholder(s.Dialect, 1)
	_, err := s.Exec(query, id)
	return err
}

func (s *Store) UpdateFile(f File) error {
	result, err := db.Update[File](s.DB).
		Set("name", f.Name).
		Set("description", f.Description).
		Set("note_body", f.NoteBody).
		Set("password_hash", f.PasswordHash).
		Set("expires_at", f.ExpiresAt).
		Set("is_public", f.IsPublic).
		Where("id = ? AND user_id = ?", f.ID, f.UserID).
		Exec()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteFile(id, userID int64) error {
	// db.Delete rebinds '?' placeholders to '$1', '$2' on PostgreSQL; raw
	// Exec passes '?' straight through and fails with a SQL syntax error.
	result, err := db.Delete[File](s.DB).
		Where("id = ? AND user_id = ?", id, userID).
		Exec()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
