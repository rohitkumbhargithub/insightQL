package services

import "testing"

func TestJWTGenerateAndVerify(t *testing.T) {
	svc := NewAuthService(nil, "test_secret_key_12345")
	u := &User{
		ID:    42,
		Email: "analyst@insightql.dev",
		Role:  "analyst",
	}

	token, err := svc.GenerateToken(u)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	gotID, gotRole, err := svc.VerifyToken(token)
	if err != nil {
		t.Fatalf("failed to verify token: %v", err)
	}
	if gotID != 42 || gotRole != "analyst" {
		t.Fatalf("expected user ID 42 and role analyst, got %d / %s", gotID, gotRole)
	}

	if _, _, err := svc.VerifyToken(token + "tampered"); err == nil {
		t.Fatal("expected tampered token to fail verification")
	}
}
