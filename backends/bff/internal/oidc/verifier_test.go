package oidc

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type tokenClaims struct {
	Scope string `json:"scope,omitempty"`
	Email string `json:"email,omitempty"`
	jwt.RegisteredClaims
}

func TestVerifierVerifySuccess(t *testing.T) {
	issuer, verifier, keyID, privateKey := setupVerifierTestFixture(t)
	token := signTestToken(t, privateKey, keyID, issuer, "bff-api", time.Now().Add(5*time.Minute))

	claims, err := verifier.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify() returned error: %v", err)
	}

	if claims.Subject != "user-123" {
		t.Fatalf("expected subject user-123, got %s", claims.Subject)
	}
	if claims.Scope != "openid profile" {
		t.Fatalf("expected scope 'openid profile', got %s", claims.Scope)
	}
}

func TestVerifierRejectsWrongIssuer(t *testing.T) {
	issuer, verifier, keyID, privateKey := setupVerifierTestFixture(t)
	token := signTestToken(t, privateKey, keyID, issuer+"-wrong", "bff-api", time.Now().Add(5*time.Minute))

	_, err := verifier.Verify(context.Background(), token)
	if err == nil {
		t.Fatal("expected Verify() to fail for wrong issuer")
	}
}

func TestVerifierRejectsWrongAudience(t *testing.T) {
	issuer, verifier, keyID, privateKey := setupVerifierTestFixture(t)
	token := signTestToken(t, privateKey, keyID, issuer, "another-audience", time.Now().Add(5*time.Minute))

	_, err := verifier.Verify(context.Background(), token)
	if err == nil {
		t.Fatal("expected Verify() to fail for wrong audience")
	}
}

func TestVerifierRejectsExpiredToken(t *testing.T) {
	issuer, verifier, keyID, privateKey := setupVerifierTestFixture(t)
	token := signTestToken(t, privateKey, keyID, issuer, "bff-api", time.Now().Add(-5*time.Minute))

	_, err := verifier.Verify(context.Background(), token)
	if err == nil {
		t.Fatal("expected Verify() to fail for expired token")
	}
}

func TestVerifierRejectsMalformedToken(t *testing.T) {
	_, verifier, _, _ := setupVerifierTestFixture(t)

	_, err := verifier.Verify(context.Background(), "not-a-jwt")
	if err == nil {
		t.Fatal("expected Verify() to fail for malformed token")
	}
}

func TestNewVerifierRejectsIssuerWithPath(t *testing.T) {
	_, err := NewVerifier(context.Background(), "https://issuer.example.com/oidc", "bff-api", http.DefaultClient)
	if err == nil {
		t.Fatal("expected NewVerifier() to reject issuer URL containing a path")
	}
}

func setupVerifierTestFixture(t *testing.T) (issuer string, verifier *Verifier, keyID string, privateKey *rsa.PrivateKey) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}

	keyID = "test-kid"

	var serverURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			writeJSON(t, w, map[string]any{"issuer": serverURL, "jwks_uri": serverURL + "/keys"})
		case "/keys":
			writeJSON(t, w, map[string]any{"keys": []any{buildJWKSKey(t, keyID, &privateKey.PublicKey)}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	serverURL = server.URL

	verifier, err = NewVerifier(context.Background(), server.URL, "bff-api", server.Client())
	if err != nil {
		t.Fatalf("failed to create verifier: %v", err)
	}

	return server.URL, verifier, keyID, privateKey
}

func signTestToken(t *testing.T, key *rsa.PrivateKey, kid string, issuer string, audience string, exp time.Time) string {
	t.Helper()

	claims := tokenClaims{
		Scope: "openid profile",
		Email: "user@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   "user-123",
			Audience:  []string{audience},
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = kid

	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	return signed
}

func buildJWKSKey(t *testing.T, kid string, key *rsa.PublicKey) map[string]any {
	t.Helper()

	n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(bigEndianIntBytes(key.E))

	return map[string]any{
		"kty": "RSA",
		"kid": kid,
		"alg": "RS256",
		"use": "sig",
		"n":   n,
		"e":   e,
	}
}

func bigEndianIntBytes(v int) []byte {
	if v == 0 {
		return []byte{0}
	}
	out := make([]byte, 0, 8)
	for v > 0 {
		out = append([]byte{byte(v & 0xff)}, out...)
		v >>= 8
	}
	return out
}

func writeJSON(t *testing.T, w http.ResponseWriter, payload any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Fatalf("failed to write json: %v", err)
	}
}
