package config

import "testing"

func TestLoadRequiresDatabaseURLs(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("READONLY_DATABASE_URL", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}
}

func TestLoadWithDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/insightql_demo")
	t.Setenv("READONLY_DATABASE_URL", "postgres://ro:ro@localhost:5432/insightql_demo")
	t.Setenv("PORT", "")
	t.Setenv("QUERY_TIMEOUT_MS", "invalid")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.QueryTimeoutMs != 5000 {
		t.Fatalf("expected default timeout 5000, got %d", cfg.QueryTimeoutMs)
	}
	if cfg.MaxQueryRows != 500 {
		t.Fatalf("expected default max rows 500, got %d", cfg.MaxQueryRows)
	}
}
