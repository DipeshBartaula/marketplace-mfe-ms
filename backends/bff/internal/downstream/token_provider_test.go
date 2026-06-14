package downstream

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"github.com/golang-jwt/jwt/v5"
)

type fakeOIDC struct {
	token string
	err   error
}

func (f fakeOIDC) TokenExchange(_ context.Context, _ string, _ string) (oidcclient.TokenSet, error) {
	if f.err != nil {
		return oidcclient.TokenSet{}, f.err
	}
	return oidcclient.TokenSet{AccessToken: f.token}, nil
}

func TestTokenProviderUsesExchangeToken(t *testing.T) {
	provider := NewTokenProvider(fakeOIDC{token: "svc-token"}, NewFallbackSigner("bff", "secret", 5*time.Minute))
	token, err := provider.TokenForAudience(context.Background(), "profile-service", auth.Claims{Subject: "u", AccessToken: "user-token"})
	if err != nil {
		t.Fatalf("TokenForAudience() err = %v", err)
	}
	if token != "svc-token" {
		t.Fatalf("expected svc-token, got %s", token)
	}
}

func TestTokenProviderFallsBackToInternalJWT(t *testing.T) {
	provider := NewTokenProvider(fakeOIDC{err: errors.New("exchange failed")}, NewFallbackSigner("bff", "secret", 5*time.Minute))
	token, err := provider.TokenForAudience(context.Background(), "profile-service", auth.Claims{Subject: "u", Email: "u@example.com", Scope: "profile"})
	if err != nil {
		t.Fatalf("TokenForAudience() err = %v", err)
	}

	parsed, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		return []byte("secret"), nil
	})
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	claims := parsed.Claims.(jwt.MapClaims)
	if claims["aud"] != "profile-service" {
		t.Fatalf("expected audience profile-service, got %v", claims["aud"])
	}
}
