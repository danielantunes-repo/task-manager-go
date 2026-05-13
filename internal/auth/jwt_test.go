package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWT_GenerateAndParse(t *testing.T) {
	secret := "this-is-a-32-byte-secret-key-1234"
	tm := NewJWTManager(secret, time.Hour)

	userID := uuid.New()
	tok, err := tm.Generate(userID, "alice@example.com")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	claims, err := tm.Parse(tok)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.UserID != userID {
		t.Errorf("UserID = %v, want %v", claims.UserID, userID)
	}
	if claims.Email != "alice@example.com" {
		t.Errorf("Email = %q", claims.Email)
	}
}

func TestJWT_RejectsTamperedToken(t *testing.T) {
	tm := NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour)
	tok, _ := tm.Generate(uuid.New(), "x@y.com")
	tampered := tok + "x"
	if _, err := tm.Parse(tampered); err == nil {
		t.Error("expected error parsing tampered token")
	}
}

func TestJWT_RejectsExpiredToken(t *testing.T) {
	tm := NewJWTManager("this-is-a-32-byte-secret-key-1234", -1*time.Minute)
	tok, _ := tm.Generate(uuid.New(), "x@y.com")
	if _, err := tm.Parse(tok); err == nil {
		t.Error("expected error for expired token")
	}
}
