package token

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestVerifierAcceptsValidToken(t *testing.T) {
	verifier, err := NewVerifier("bff", "profile-service", "secret")
	if err != nil {
		t.Fatalf("NewVerifier() err = %v", err)
	}
	token := mustSignToken(t, "secret", map[string]any{
		"iss":   "bff",
		"aud":   "profile-service",
		"sub":   "user-123",
		"email": "u@example.com",
		"scope": "profile:write",
		"exp":   time.Now().Add(5 * time.Minute).Unix(),
		"iat":   time.Now().Unix(),
	})

	claims, err := verifier.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify() err = %v", err)
	}
	if claims.Subject != "user-123" {
		t.Fatalf("expected subject user-123, got %s", claims.Subject)
	}
}

func TestVerifierRejectsWrongAudience(t *testing.T) {
	verifier, err := NewVerifier("bff", "profile-service", "secret")
	if err != nil {
		t.Fatalf("NewVerifier() err = %v", err)
	}
	token := mustSignToken(t, "secret", map[string]any{
		"iss": "bff",
		"aud": "other-service",
		"sub": "user-123",
		"exp": time.Now().Add(5 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
	})

	if _, err := verifier.Verify(context.Background(), token); err == nil {
		t.Fatal("expected Verify() to fail")
	}
}

func TestVerifierRejectsExpiredToken(t *testing.T) {
	verifier, err := NewVerifier("bff", "profile-service", "secret")
	if err != nil {
		t.Fatalf("NewVerifier() err = %v", err)
	}
	token := mustSignToken(t, "secret", map[string]any{
		"iss": "bff",
		"aud": "profile-service",
		"sub": "user-123",
		"exp": time.Now().Add(-5 * time.Minute).Unix(),
		"iat": time.Now().Add(-10 * time.Minute).Unix(),
	})

	if _, err := verifier.Verify(context.Background(), token); err == nil {
		t.Fatal("expected Verify() to fail")
	}
}

func mustSignToken(t *testing.T, secret string, claims map[string]any) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(claims))
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}
