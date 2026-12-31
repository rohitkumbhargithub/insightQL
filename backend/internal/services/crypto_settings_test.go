package services

import (
	"crypto/sha256"
	"testing"
)

func TestEncryptDecryptAESGCM(t *testing.T) {
	sum := sha256.Sum256([]byte("test_secret_key"))
	key := sum[:]

	original := "postgres://postgres:mysecret@localhost:5432/metalman?sslmode=disable"
	enc, err := EncryptAESGCM(original, key)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	if enc == original {
		t.Fatal("ciphertext must not equal plaintext")
	}

	dec, err := DecryptAESGCM(enc, key)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if dec != original {
		t.Fatalf("expected %q, got %q", original, dec)
	}

	if got := MaskDatabaseURL(original); got != "postgres://••••@localhost:5432/metalman" {
		t.Fatalf("unexpected masked URL: %s", got)
	}
}
