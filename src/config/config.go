package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds the runtime settings loaded from the environment.
type Config struct {
	Database      string
	TelegramToken string
	TelegramChat  string
	Port          string
	MaxUpload     int64
	ChunkSize     int64
}

// Load reads configuration from environment variables (populated from .env by main).
func Load() Config {
	return Config{
		Database:      strings.TrimSpace(os.Getenv("PGS_URL")),
		TelegramToken: strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")),
		TelegramChat:  strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID")),
		Port:          strings.TrimSpace(os.Getenv("PORT")),
		MaxUpload:     maxUploadBytes(),
		ChunkSize:     20 << 20, // 20MB per Telegram document (safe under 25MB limit)
	}
}

// TelegramReady reports whether the bot credentials needed for storage are set.
func (c Config) TelegramReady() bool {
	return c.TelegramToken != "" && c.TelegramChat != ""
}

func maxUploadBytes() int64 {
	const defaultMax = 100 << 20 // 100 MiB total; stored as 20MB chunks in Telegram
	if raw := strings.TrimSpace(os.Getenv("MAX_UPLOAD_MB")); raw != "" {
		if mb, err := strconv.ParseInt(raw, 10, 64); err == nil && mb > 0 {
			return mb << 20
		}
	}
	return defaultMax
}
