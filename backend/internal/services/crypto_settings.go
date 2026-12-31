package services

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SavedDatabase represents a saved PostgreSQL connection (without exposing the raw URL).
type SavedDatabase struct {
	ID           int       `json:"id"`
	Label        string    `json:"label"`
	DatabaseName string    `json:"database_name"`
	MaskedURL    string    `json:"masked_url"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

// SettingsStore persists encrypted runtime secrets (Target DB URL, Gemini API Key) in PostgreSQL.
type SettingsStore struct {
	appPool *pgxpool.Pool
	encKey  []byte // 32-byte AES-256 key derived from JWT_SECRET
}

// NewSettingsStore creates a SettingsStore with a 32-byte AES-256 key.
func NewSettingsStore(appPool *pgxpool.Pool, secret string) *SettingsStore {
	sum := sha256.Sum256([]byte(secret))
	return &SettingsStore{
		appPool: appPool,
		encKey:  sum[:],
	}
}

// EnsureTable creates the app_settings and database_connections tables if they do not exist.
func (s *SettingsStore) EnsureTable(ctx context.Context) error {
	ddl := `
		CREATE TABLE IF NOT EXISTS app_settings (
			key VARCHAR(100) PRIMARY KEY,
			encrypted_value TEXT NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS database_connections (
			id SERIAL PRIMARY KEY,
			label VARCHAR(120) NOT NULL,
			database_name VARCHAR(120) NOT NULL,
			masked_url VARCHAR(255) NOT NULL,
			encrypted_url TEXT NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`
	_, err := s.appPool.Exec(ctx, ddl)
	return err
}

// SeedDefaultDatabase inserts the initial .env target DB if database_connections is empty.
func (s *SettingsStore) SeedDefaultDatabase(ctx context.Context, label, dbName, rawURL string) error {
	var count int
	if err := s.appPool.QueryRow(ctx, `SELECT COUNT(*) FROM database_connections`).Scan(&count); err != nil {
		return err
	}
	if count > 0 || strings.TrimSpace(rawURL) == "" {
		return nil
	}
	_, err := s.AddDatabase(ctx, label, dbName, rawURL, true)
	return err
}

// AddDatabase encrypts rawURL and stores a new database connection.
func (s *SettingsStore) AddDatabase(ctx context.Context, label, dbName, rawURL string, activate bool) (*SavedDatabase, error) {
	cleanLabel := strings.TrimSpace(label)
	if cleanLabel == "" {
		cleanLabel = dbName
	}
	enc, err := EncryptAESGCM(rawURL, s.encKey)
	if err != nil {
		return nil, err
	}

	if activate {
		_, _ = s.appPool.Exec(ctx, `UPDATE database_connections SET is_active = FALSE`)
	}

	var rec SavedDatabase
	err = s.appPool.QueryRow(ctx, `
		INSERT INTO database_connections (label, database_name, masked_url, encrypted_url, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, label, database_name, masked_url, is_active, created_at
	`, cleanLabel, dbName, MaskDatabaseURL(rawURL), enc, activate).Scan(
		&rec.ID, &rec.Label, &rec.DatabaseName, &rec.MaskedURL, &rec.IsActive, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// ListDatabases returns all saved database connections (with masked URLs only).
func (s *SettingsStore) ListDatabases(ctx context.Context) ([]SavedDatabase, error) {
	rows, err := s.appPool.Query(ctx, `
		SELECT id, label, database_name, masked_url, is_active, created_at
		FROM database_connections
		ORDER BY is_active DESC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]SavedDatabase, 0)
	for rows.Next() {
		var d SavedDatabase
		if err := rows.Scan(&d.ID, &d.Label, &d.DatabaseName, &d.MaskedURL, &d.IsActive, &d.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

// GetDatabaseURL decrypts the connection URL for a saved database ID.
func (s *SettingsStore) GetDatabaseURL(ctx context.Context, id int) (string, string, error) {
	var enc, dbName string
	err := s.appPool.QueryRow(ctx, `SELECT encrypted_url, database_name FROM database_connections WHERE id = $1`, id).Scan(&enc, &dbName)
	if err != nil {
		return "", "", fmt.Errorf("saved database not found")
	}
	plain, err := DecryptAESGCM(enc, s.encKey)
	if err != nil {
		return "", "", err
	}
	return plain, dbName, nil
}

// SetActiveDatabase marks the given database ID as active.
func (s *SettingsStore) SetActiveDatabase(ctx context.Context, id int) error {
	if _, err := s.appPool.Exec(ctx, `UPDATE database_connections SET is_active = FALSE`); err != nil {
		return err
	}
	_, err := s.appPool.Exec(ctx, `UPDATE database_connections SET is_active = TRUE WHERE id = $1`, id)
	return err
}

// GetActiveDatabaseURL returns the currently active saved database URL (or "", nil if none).
func (s *SettingsStore) GetActiveDatabaseURL(ctx context.Context) (string, error) {
	var enc string
	err := s.appPool.QueryRow(ctx, `SELECT encrypted_url FROM database_connections WHERE is_active = TRUE LIMIT 1`).Scan(&enc)
	if err != nil {
		return "", nil
	}
	return DecryptAESGCM(enc, s.encKey)
}

// DeleteDatabase removes a non-active saved database connection.
func (s *SettingsStore) DeleteDatabase(ctx context.Context, id int) error {
	var isActive bool
	err := s.appPool.QueryRow(ctx, `SELECT is_active FROM database_connections WHERE id = $1`, id).Scan(&isActive)
	if err != nil {
		return fmt.Errorf("saved database not found")
	}
	if isActive {
		return fmt.Errorf("cannot delete the currently active database; switch to another database first")
	}
	_, err = s.appPool.Exec(ctx, `DELETE FROM database_connections WHERE id = $1`, id)
	return err
}

// SetEncrypted encrypts plainValue with AES-256-GCM and upserts it into app_settings.
func (s *SettingsStore) SetEncrypted(ctx context.Context, key, plainValue string) error {
	cipherText, err := EncryptAESGCM(plainValue, s.encKey)
	if err != nil {
		return err
	}
	_, err = s.appPool.Exec(ctx, `
		INSERT INTO app_settings (key, encrypted_value, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (key) DO UPDATE SET encrypted_value = EXCLUDED.encrypted_value, updated_at = NOW()
	`, key, cipherText)
	return err
}

// GetDecrypted retrieves and decrypts a setting value (returns "", nil if not set).
func (s *SettingsStore) GetDecrypted(ctx context.Context, key string) (string, error) {
	var cipherText string
	err := s.appPool.QueryRow(ctx, `SELECT encrypted_value FROM app_settings WHERE key = $1`, key).Scan(&cipherText)
	if err != nil {
		return "", nil
	}
	return DecryptAESGCM(cipherText, s.encKey)
}

// EncryptAESGCM encrypts plaintext using AES-256-GCM and returns base64(nonce + ciphertext).
func EncryptAESGCM(plainText string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptAESGCM decodes base64(nonce + ciphertext) and decrypts using AES-256-GCM.
func DecryptAESGCM(encoded string, key []byte) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("invalid encrypted payload")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, cipherBytes := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, cipherBytes, nil)
	if err != nil {
		return "", fmt.Errorf("decryption failed")
	}
	return string(plain), nil
}

// MaskSecret returns a safe preview like "AQ.A••••vpbw" without exposing the full key.
func MaskSecret(val string) string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) <= 8 {
		return "••••••••"
	}
	return trimmed[:4] + "••••" + trimmed[len(trimmed)-4:]
}

// MaskDatabaseURL returns a safe preview like "postgres://••••@localhost:5432/metalman".
func MaskDatabaseURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return MaskSecret(rawURL)
	}
	return fmt.Sprintf("%s://••••@%s%s", u.Scheme, u.Host, u.Path)
}
