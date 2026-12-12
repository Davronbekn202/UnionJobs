package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort            string
	Env                   string
	AllowedOrigins        []string
	DBHost                string
	DBPort                string
	DBUser                string
	DBPassword            string
	DBName                string
	DBSSLMode             string
	TelegramBotToken      string
	TelegramMiniAppURL    string
	GeminiAPIKey          string
	GeminiModel           string
	GeminiEnabled         bool
	GeminiDailyLimit      int
	GeminiMaxOutputTokens int
}

func Load() *Config {
	_ = godotenv.Load()

	origins := getEnv("ALLOWED_ORIGINS", "http://localhost:3000")
	dailyLimit, _ := strconv.Atoi(getEnv("GEMINI_DAILY_LIMIT", "10"))
	maxTokens, _ := strconv.Atoi(getEnv("GEMINI_MAX_OUTPUT_TOKENS", "800"))

	return &Config{
		ServerPort:            getEnv("SERVER_PORT", "8080"),
		Env:                   getEnv("ENV", "development"),
		AllowedOrigins:        strings.Split(origins, ","),
		DBHost:                getEnv("DB_HOST", "localhost"),
		DBPort:                getEnv("DB_PORT", "5432"),
		DBUser:                getEnv("DB_USER", "unionjobs"),
		DBPassword:            getEnv("DB_PASSWORD", "unionjobs_secret"),
		DBName:                getEnv("DB_NAME", "unionjobs_db"),
		DBSSLMode:             getEnv("DB_SSLMODE", "disable"),
		TelegramBotToken:      getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramMiniAppURL:    getEnv("TELEGRAM_MINI_APP_URL", ""),
		GeminiAPIKey:          getEnv("GEMINI_API_KEY", ""),
		GeminiModel:           getEnv("GEMINI_MODEL", "gemini-2.5-flash"),
		GeminiEnabled:         getEnv("GEMINI_ENABLED", "true") == "true",
		GeminiDailyLimit:      dailyLimit,
		GeminiMaxOutputTokens: maxTokens,
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(value)
	}
	return fallback
}
