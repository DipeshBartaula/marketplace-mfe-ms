package token

import (
	"context"
	"fmt"
	"strings"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"github.com/golang-jwt/jwt/v5"
)

type Verifier struct {
	issuer   string
	audience string
	secret   []byte
}

func NewVerifier(issuer string, audience string, secret string) (*Verifier, error) {
	issuer = strings.TrimSpace(issuer)
	audience = strings.TrimSpace(audience)
	secret = strings.TrimSpace(secret)
	if issuer == "" {
		return nil, fmt.Errorf("issuer is required")
	}
	if audience == "" {
		return nil, fmt.Errorf("audience is required")
	}
	if secret == "" {
		return nil, fmt.Errorf("secret is required")
	}
	return &Verifier{issuer: issuer, audience: audience, secret: []byte(secret)}, nil
}

func (v *Verifier) Verify(_ context.Context, rawToken string) (auth.Claims, error) {
	token, err := jwt.Parse(rawToken, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unsupported signing algorithm")
		}
		return v.secret, nil
	},
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
	)
	if err != nil {
		return auth.Claims{}, fmt.Errorf("token validation failed: %w", err)
	}
	if !token.Valid {
		return auth.Claims{}, fmt.Errorf("token validation failed")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return auth.Claims{}, fmt.Errorf("invalid token claims")
	}
	subject, _ := claims["sub"].(string)
	email, _ := claims["email"].(string)
	scope, _ := claims["scope"].(string)
	accessToken, _ := claims["access_token"].(string)
	if subject == "" {
		return auth.Claims{}, fmt.Errorf("subject is required")
	}
	return auth.Claims{Subject: subject, Email: email, Scope: scope, AccessToken: accessToken, RawToken: rawToken}, nil
}
