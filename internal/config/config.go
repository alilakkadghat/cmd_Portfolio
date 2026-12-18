package config

import (
	"os"
	"strconv"
)

type Config struct {
	Host            string
	Port            int
	HostKeyPath     string
	ProfilePath     string
	DBPath          string
	GeminiAPIKey    string
	GeminiModel     string
	GitHubToken     string
	WebhookURL      string
	TelegramBotTok  string
	TelegramChatID  string
}

func Load() Config {
	port := 2222
	if p := os.Getenv("SSH_PORT"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			port = parsed
		}
	}

	return Config{
		Host:           getEnv("SSH_HOST", "0.0.0.0"),
		Port:           port,
		HostKeyPath:    getEnv("SSH_HOST_KEY", "storage/id_ed25519"),
		ProfilePath:    getEnv("PROFILE_PATH", "data/profile.json"),
		DBPath:         getEnv("DB_PATH", "storage/portfolio.db"),
		GeminiAPIKey:   os.Getenv("GEMINI_API_KEY"),
		GeminiModel:    getEnv("GEMINI_MODEL", "gemini-2.5-flash-lite"),
		GitHubToken:    os.Getenv("GITHUB_TOKEN"),
		WebhookURL:     os.Getenv("WEBHOOK_URL"),
		TelegramBotTok: os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID: os.Getenv("TELEGRAM_CHAT_ID"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
