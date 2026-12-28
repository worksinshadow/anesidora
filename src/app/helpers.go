package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const publicAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// PublicID generates a short, URL-safe, unguessable gift identifier.
func PublicID() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, len(buf))
	for i, b := range buf {
		out[i] = publicAlphabet[int(b)%len(publicAlphabet)]
	}
	return string(out), nil
}

// ExpirationFromPreset converts a UI preset into an absolute expiry time.
// An empty or lifetime preset returns nil (never expires).
func ExpirationFromPreset(preset string, customHours int) (*time.Time, error) {
	now := time.Now().UTC()
	var d time.Duration
	switch strings.TrimSpace(preset) {
	case "", "0", "lifetime":
		return nil, nil
	case "1h":
		d = time.Hour
	case "24h":
		d = 24 * time.Hour
	case "7d":
		d = 7 * 24 * time.Hour
	case "30d":
		d = 30 * 24 * time.Hour
	case "custom":
		if customHours < 1 || customHours > 8760 {
			return nil, errors.New("custom expiration must be between 1 and 8760 hours")
		}
		d = time.Duration(customHours) * time.Hour
	default:
		return nil, errors.New("unknown expiration option")
	}
	exp := now.Add(d)
	return &exp, nil
}

// SafeRedirect returns the first local relative path from candidates, or fallback.
// It rejects absolute URLs, scheme-relative paths, backslashes and control characters
// so a "next" parameter cannot turn into an open redirect.
func SafeRedirect(fallback string, candidates ...string) string {
	for _, raw := range candidates {
		target := strings.TrimSpace(raw)
		if target == "" || !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") ||
			strings.Contains(target, "\\") || strings.ContainsAny(target, "\r\n") {
			continue
		}
		return target
	}
	return fallback
}

// SafeFilename keeps only a clean base name (no path traversal or control characters).
func SafeFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	var b strings.Builder
	for _, r := range name {
		if unicode.IsControl(r) || r == '/' || r == '\\' || r == '"' {
			continue
		}
		b.WriteRune(r)
	}
	clean := strings.TrimSpace(b.String())
	if clean == "" || clean == "." || clean == ".." {
		return "gift"
	}
	if len(clean) > 200 {
		ext := filepath.Ext(clean)
		clean = clean[:200-len(ext)] + ext
	}
	return clean
}

// FileCategory returns a coarse type used to choose icons and badges.
func FileCategory(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	switch ext {
	case "png", "jpg", "jpeg", "gif", "webp", "svg", "bmp", "avif":
		return "image"
	case "mp4", "webm", "mov", "mkv", "avi", "m4v":
		return "video"
	case "mp3", "wav", "ogg", "flac", "aac", "m4a":
		return "audio"
	case "zip", "rar", "7z", "tar", "gz", "bz2", "xz":
		return "archive"
	case "pdf", "doc", "docx", "odt", "txt", "md", "rtf", "xls", "xlsx", "ppt", "pptx":
		return "document"
	case "go", "js", "ts", "py", "rs", "java", "c", "cpp", "html", "css", "json", "xml", "sql", "sh", "php":
		return "code"
	default:
		return "other"
	}
}

func FormatBytes(size int64) string {
	if size <= 0 {
		return "—"
	}
	units := []string{"B", "KB", "MB", "GB"}
	value := float64(size)
	index := 0
	for value >= 1024 && index < len(units)-1 {
		value /= 1024
		index++
	}
	if index == 0 {
		return fmt.Sprintf("%d B", size)
	}
	return fmt.Sprintf("%.1f %s", value, units[index])
}

func TimeLeft(exp *time.Time) string {
	if exp == nil {
		return "Never expires"
	}
	remaining := time.Until(*exp)
	if remaining <= 0 {
		return "Expired"
	}
	switch {
	case remaining < time.Hour:
		return fmt.Sprintf("%d min left", int(remaining.Minutes())+1)
	case remaining < 48*time.Hour:
		return fmt.Sprintf("%d hours left", int(remaining.Hours())+1)
	default:
		return fmt.Sprintf("%d days left", int(remaining.Hours()/24)+1)
	}
}
