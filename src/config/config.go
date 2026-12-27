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
}

// Load reads configuration from environment variables (populated from .env by main).
func Load() Config {
	return Config{
		Database:      strings.TrimSpace(os.Getenv("PGS_URL")),
		TelegramToken: strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")),
		TelegramChat:  strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID")),
		Port:          strings.TrimSpace(os.Getenv("PORT")),
		MaxUpload:     maxUploadBytes(),
	}
}

// TelegramReady reports whether the bot credentials needed for storage are set.
func (c Config) TelegramReady() bool {
	return c.TelegramToken != "" && c.TelegramChat != ""
}

func maxUploadBytes() int64 {
	const telegramLimit = 50 << 20 // Bot API document upload limit: 50 MiB
	if raw := strings.TrimSpace(os.Getenv("MAX_UPLOAD_MB")); raw != "" {
		if mb, err := strconv.ParseInt(raw, 10, 64); err == nil && mb > 0 {
			limit := mb << 20
			if limit < telegramLimit {
				return limit
			}
		}
	}
	return telegramLimit
}
