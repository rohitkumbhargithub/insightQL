package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/joho/godotenv"
)

// Config holds all runtime settings loaded from environment variables.
type Config struct {
	mu                  sync.RWMutex
	Port                string
	CorsOrigin          string
	JWTSecret           string
	DatabaseURL         string
	ReadOnlyDatabaseURL string
	QueryTimeoutMs      int
	MaxQueryRows        int
	AIProvider          string
	AIModel             string
	GeminiAPIKey        string
	OpenAIAPIKey        string
}

// GetAISettings returns the current AI provider, model, and API keys safely.
func (c *Config) GetAISettings() (provider, model, geminiKey, openAIKey string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.AIProvider, c.AIModel, c.GeminiAPIKey, c.OpenAIAPIKey
}

// GetLimits returns the current query timeout and max rows safely.
func (c *Config) GetLimits() (timeoutMs, maxRows int) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.QueryTimeoutMs, c.MaxQueryRows
}

// UpdateRuntime updates AI provider/model and query guardrails safely at runtime.
func (c *Config) UpdateRuntime(provider, model string, timeoutMs, maxRows int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if provider != "" {
		p := strings.ToLower(strings.TrimSpace(provider))
		if p != "gemini" && p != "openai" {
			return fmt.Errorf("unsupported ai_provider %q (use 'gemini' or 'openai')", provider)
		}
		c.AIProvider = p
	}
	if strings.TrimSpace(model) != "" {
		c.AIModel = strings.TrimSpace(model)
	}
	if timeoutMs > 0 && timeoutMs <= 30000 {
		c.QueryTimeoutMs = timeoutMs
	}
	if maxRows > 0 && maxRows <= 5000 {
		c.MaxQueryRows = maxRows
	}
	return nil
}

// SetAIKeys updates Gemini/OpenAI API keys safely at runtime.
func (c *Config) SetAIKeys(geminiKey, openAIKey string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if strings.TrimSpace(geminiKey) != "" {
		c.GeminiAPIKey = strings.TrimSpace(geminiKey)
	}
	if strings.TrimSpace(openAIKey) != "" {
		c.OpenAIAPIKey = strings.TrimSpace(openAIKey)
	}
}

// Load reads .env (if present) and parses required/defaulted environment variables.
func Load() (*Config, error) {
	// Ignore error if .env does not exist (e.g. production env vars injected directly)
	_ = godotenv.Load()

	cfg := &Config{
		Port:                getEnv("PORT", "8080"),
		CorsOrigin:          getEnv("CORS_ORIGIN", "http://localhost:5173"),
		JWTSecret:           getEnv("JWT_SECRET", "insightql_dev_secret_change_me"),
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
