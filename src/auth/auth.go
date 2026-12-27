package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"anesidora-go/src/store"

	"github.com/RyannKim327/constellation"
)

const (
	sessionCookie = "anesidora_session"
	sessionDays   = 30
	pbkdf2Iter    = 210_000
)

// RandomToken returns a hex-encoded cryptographically random token of n bytes.
func RandomToken(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// HashPassword derives a salted PBKDF2-SHA256 hash for an account password.
func HashPassword(plain string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, plain, salt, pbkdf2Iter, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2$%d$%s$%s", pbkdf2Iter, hex.EncodeToString(salt), hex.EncodeToString(key)), nil
}

// VerifyPassword checks a plain password against a stored PBKDF2 hash.
func VerifyPassword(plain, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2" {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 1 || iterations > 2_000_000 {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(parts[3])
	if err != nil || len(expected) != 32 {
		return false
	}
	actual, err := pbkdf2.Key(sha256.New, plain, salt, iterations, len(expected))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

// StartSession creates a server-side session and sets its HttpOnly cookie.
func StartSession(r *constellation.Request, w constellation.Response, s *store.Store, userID int64) error {
	token, err := RandomToken(32)
	if err != nil {
		return err
	}
	expires := time.Now().Add(sessionDays * 24 * time.Hour)
	if err := s.CreateSession(token, userID, expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
	})
	return nil
}

// EndSession removes the current session from the database and browser.
func EndSession(r *constellation.Request, w constellation.Response, s *store.Store) {
	if cookie, err := (*http.Request)(r).Cookie(sessionCookie); err == nil {
		_ = s.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
	})
}

// CurrentUser resolves the signed-in user from the session cookie, if any.
func CurrentUser(r *constellation.Request, s *store.Store) (store.User, bool) {
	cookie, err := (*http.Request)(r).Cookie(sessionCookie)
	if err != nil {
		return store.User{}, false
	}
	user, err := s.SessionUser(cookie.Value)
	if err != nil {
		if !errors.Is(err, store.ErrUnauthorized) {
			// Do not fail the whole page on a transient DB error; treat as guest.
			return store.User{}, false
		}
		return store.User{}, false
	}
	return user, true
}
