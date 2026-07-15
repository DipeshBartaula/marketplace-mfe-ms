package auth

import (
	"context"
	"fmt"
	"strings"
)

type Claims struct {
	Subject      string
	Scope        string
	Email        string
	DisplayName  string
	Username     string
	FirstName    string
	LastName     string
	Nickname     string
	Gender       string
	Language     string
	RawToken     string
	AccessToken  string
	RefreshToken string
	IDToken      string
	SessionID    string
	CSRFToken    string
}

type TokenVerifier interface {
	Verify(ctx context.Context, rawToken string) (Claims, error)
}

type contextKey string

const claimsContextKey contextKey = "authClaims"

func WithClaims(ctx context.Context, claims Claims) context.Context {
	return context.WithValue(ctx, claimsContextKey, claims)
}

func ClaimsFromContext(ctx context.Context) (Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(Claims)
	return claims, ok
}

func ExtractBearerToken(authHeader string) (string, error) {
	parts := strings.SplitN(strings.TrimSpace(authHeader), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", fmt.Errorf("invalid Authorization header, expected Bearer token")
	}
	return strings.TrimSpace(parts[1]), nil
}
