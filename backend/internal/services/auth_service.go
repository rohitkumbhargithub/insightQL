package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	DemoUserEmail    = "demo@insightql.dev"
	DemoUserPassword = "demo1234"
	DemoUserName     = "Demo Analyst"
)

// User represents an authenticated InsightQL user.
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// AuthService manages user accounts, bcrypt passwords, and HMAC-SHA256 JWT tokens.
type AuthService struct {
	appPool   *pgxpool.Pool
	jwtSecret []byte
}

// NewAuthService creates an AuthService.
func NewAuthService(appPool *pgxpool.Pool, jwtSecret string) *AuthService {
	return &AuthService{
		appPool:   appPool,
		jwtSecret: []byte(jwtSecret),
	}
}

// EnsureSchemaAndDemoUser creates auth/pinned_charts tables if missing and seeds the Demo Analyst account.
func (s *AuthService) EnsureSchemaAndDemoUser(ctx context.Context) error {
	ddl := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(120) NOT NULL,
			email VARCHAR(180) NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			role VARCHAR(30) NOT NULL DEFAULT 'analyst',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		ALTER TABLE query_history ADD COLUMN IF NOT EXISTS user_id INTEGER REFERENCES users(id) ON DELETE CASCADE;
		CREATE TABLE IF NOT EXISTS pinned_charts (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			title VARCHAR(180) NOT NULL,
			question TEXT,
			sql_query TEXT NOT NULL,
			chart_type VARCHAR(30) NOT NULL DEFAULT 'bar',
			chart_hint VARCHAR(30),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`
	if _, err := s.appPool.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("failed to ensure auth/pinned_charts schema: %w", err)
	}

	var exists bool
	err := s.appPool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", DemoUserEmail).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		_, _, err = s.createUserWithRole(ctx, DemoUserName, DemoUserEmail, DemoUserPassword, "admin")
		return err
	}
	// Ensure Demo Analyst always has admin role so portfolio reviewers can test all features
	_, err = s.appPool.Exec(ctx, "UPDATE users SET role = 'admin' WHERE email = $1 AND role <> 'admin'", DemoUserEmail)
	return err
}

// Register creates a new viewer user and returns the user + signed JWT.
func (s *AuthService) Register(ctx context.Context, name, email, password string) (*User, string, error) {
	return s.createUserWithRole(ctx, name, email, password, "viewer")
}

func (s *AuthService) createUserWithRole(ctx context.Context, name, email, password, role string) (*User, string, error) {
	cleanName := strings.TrimSpace(name)
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	if cleanName == "" || cleanEmail == "" || len(password) < 6 {
		return nil, "", fmt.Errorf("name, valid email, and password (min 6 chars) are required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	var u User
	query := `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, role, created_at
	`
	if err := s.appPool.QueryRow(ctx, query, cleanName, cleanEmail, string(hash), role).Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt,
	); err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, "", fmt.Errorf("an account with email %s already exists", cleanEmail)
		}
		return nil, "", err
	}

	token, err := s.GenerateToken(&u)
	if err != nil {
		return nil, "", err
	}
	return &u, token, nil
}

// ListUsers returns all registered users for admin role management.
func (s *AuthService) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.appPool.Query(ctx, `SELECT id, name, email, role, created_at FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// UpdateUserRole promotes or demotes a user between 'admin' and 'viewer'.
func (s *AuthService) UpdateUserRole(ctx context.Context, userID int, role string) (*User, error) {
	cleanRole := strings.ToLower(strings.TrimSpace(role))
	if cleanRole != "admin" && cleanRole != "viewer" {
		return nil, fmt.Errorf("invalid role %q (must be 'admin' or 'viewer')", role)
	}
	var u User
	err := s.appPool.QueryRow(ctx, `
		UPDATE users SET role = $1 WHERE id = $2
		RETURNING id, name, email, role, created_at
	`, cleanRole, userID).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	return &u, nil
}

// Login verifies email/password and returns the user + signed JWT.
func (s *AuthService) Login(ctx context.Context, email, password string) (*User, string, error) {
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	if cleanEmail == "" || password == "" {
		return nil, "", fmt.Errorf("email and password are required")
	}

	var u User
	var hash string
	query := `SELECT id, name, email, role, password_hash, created_at FROM users WHERE email = $1`
	err := s.appPool.QueryRow(ctx, query, cleanEmail).Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &hash, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", fmt.Errorf("invalid email or password")
		}
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return nil, "", fmt.Errorf("invalid email or password")
	}

	token, err := s.GenerateToken(&u)
	if err != nil {
		return nil, "", err
	}
	return &u, token, nil
}

// LoginDemo signs in the seeded Demo Analyst account.
func (s *AuthService) LoginDemo(ctx context.Context) (*User, string, error) {
	return s.Login(ctx, DemoUserEmail, DemoUserPassword)
}

// GetUserByID fetches a user by ID.
func (s *AuthService) GetUserByID(ctx context.Context, id int) (*User, error) {
	var u User
	err := s.appPool.QueryRow(ctx,
		`SELECT id, name, email, role, created_at FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

type jwtClaims struct {
	UserID int    `json:"sub"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
}

// GenerateToken creates a signed HS256 JWT valid for 7 days.
func (s *AuthService) GenerateToken(u *User) (string, error) {
	headerB64 := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims := jwtClaims{
		UserID: u.ID,
		Email:  u.Email,
		Role:   u.Role,
		Exp:    time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(claimsBytes)
	signingInput := headerB64 + "." + payloadB64

	mac := hmac.New(sha256.New, s.jwtSecret)
	mac.Write([]byte(signingInput))
	sigB64 := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sigB64, nil
}

// VerifyToken validates an HS256 JWT and returns the user ID and role.
func (s *AuthService) VerifyToken(tokenStr string) (int, string, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return 0, "", fmt.Errorf("invalid token format")
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, s.jwtSecret)
	mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)

	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(expectedSig, actualSig) {
		return 0, "", fmt.Errorf("invalid token signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, "", fmt.Errorf("invalid token payload")
	}

	var claims jwtClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return 0, "", fmt.Errorf("invalid token claims")
	}
	if time.Now().Unix() > claims.Exp {
		return 0, "", fmt.Errorf("token expired")
	}
	if claims.UserID <= 0 {
		return 0, "", fmt.Errorf("invalid subject")
	}
	return claims.UserID, claims.Role, nil
}
