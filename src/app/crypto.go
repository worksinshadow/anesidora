package app

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

// Sealed-note encryption: AES-256-GCM with a PBKDF2-SHA256 key derived from the
// gift password and a per-note random salt. The stored form is
//
//	aesgcm1$<base64(salt || nonce || ciphertext)>
//
// The "aesgcm1$" marker lets us tell a sealed body from raw text, and the GCM
// auth tag makes a wrong password (or tampering) fail loudly instead of
// returning garbage. This mirrors the KDF already used for account passwords.
const (
	noteCipherPrefix = "aesgcm1$"
	noteSaltBytes    = 16
	noteNonceBytes   = 12
	noteKeyBytes     = 32
	notePBKDF2Iter   = 210_000
)

// ErrBadPassword is returned when a sealed note cannot be decrypted with the
// supplied password (wrong password or corrupted ciphertext).
var ErrBadPassword = errors.New("incorrect password")

// IsSealedNote reports whether a stored note body is an encrypted blob.
func IsSealedNote(body string) bool {
	return strings.HasPrefix(body, noteCipherPrefix)
}

// sealNoteKey derives the AES key from a password and salt.
func sealNoteKey(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, notePBKDF2Iter, noteKeyBytes)
}

// EncryptNote seals plaintext with a password and returns the stored blob.
func EncryptNote(plaintext, password string) (string, error) {
	if password == "" {
		return "", errors.New("a password is required to seal a note")
	}
	salt := make([]byte, noteSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := sealNoteKey(password, salt)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, noteNonceBytes)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	combined := gcm.Seal(nil, nonce, []byte(plaintext), nil)

	buf := make([]byte, 0, len(salt)+len(nonce)+len(combined))
	buf = append(buf, salt...)
	buf = append(buf, nonce...)
	buf = append(buf, combined...)
	return noteCipherPrefix + base64.StdEncoding.EncodeToString(buf), nil
}

// DecryptNote reveals a stored note body. Raw (unsealed) text is returned
// unchanged; a sealed body is decrypted with the password, or ErrBadPassword
// is returned when the password is wrong or the blob is corrupt.
func DecryptNote(body, password string) (string, error) {
	if !IsSealedNote(body) {
		return body, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(body, noteCipherPrefix))
	if err != nil || len(raw) < noteSaltBytes+noteNonceBytes {
		return "", ErrBadPassword
	}
	salt := raw[:noteSaltBytes]
	nonce := raw[noteSaltBytes : noteSaltBytes+noteNonceBytes]
	ciphertext := raw[noteSaltBytes+noteNonceBytes:]

	key, err := sealNoteKey(password, salt)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", ErrBadPassword
	}
	return string(plaintext), nil
}