package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all runtime settings loaded from environment variables.
type Config struct {
	Port                string
	CorsOrigin          string
	DatabaseURL         string
	ReadOnlyDatabaseURL string
	QueryTimeoutMs      int
	MaxQueryRows        int
	AIProvider          string
	AIModel             string
	GeminiAPIKey        string
	OpenAIAPIKey        string
}

// Load reads .env (if present) and parses required/defaulted environment variables.
func Load() (*Config, error) {
	// Ignore error if .env does not exist (e.g. production env vars injected directly)
	_ = godotenv.Load()

	cfg := &Config{
		Port:                getEnv("PORT", "8080"),
		CorsOrigin:          getEnv("CORS_ORIGIN", "http://localhost:5173"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		ReadOnlyDatabaseURL: os.Getenv("READONLY_DATABASE_URL"),
		QueryTimeoutMs:      getEnvInt("QUERY_TIMEOUT_MS", 5000),
		MaxQueryRows:        getEnvInt("MAX_QUERY_ROWS", 500),
		AIProvider:          getEnv("AI_PROVIDER", "gemini"),
		AIModel:             getEnv("AI_MODEL", "gemini-3.5-flash-lite"),
		GeminiAPIKey:        os.Getenv("GEMINI_API_KEY"),
		OpenAIAPIKey:        os.Getenv("OPENAI_API_KEY"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is required")
	}
	if cfg.ReadOnlyDatabaseURL == "" {
		return nil, fmt.Errorf("READONLY_DATABASE_URL environment variable is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(val)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
