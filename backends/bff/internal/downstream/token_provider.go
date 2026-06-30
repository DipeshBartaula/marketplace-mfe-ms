package downstream

import (
	"context"
	"fmt"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"github.com/golang-jwt/jwt/v5"
)

type TokenProvider struct {
	oidcClient OIDCClient
	fallback   *FallbackSigner
}

type OIDCClient interface {
	TokenExchange(ctx context.Context, subjectToken string, audience string) (oidcclient.TokenSet, error)
}

func NewTokenProvider(oidcClient OIDCClient, fallback *FallbackSigner) *TokenProvider {
	return &TokenProvider{
		oidcClient: oidcClient,
		fallback:   fallback,
	}
}

func (p *TokenProvider) TokenForAudience(ctx context.Context, audience string, user auth.Claims) (string, error) {
	if p.oidcClient != nil && user.AccessToken != "" {
		tokens, err := p.oidcClient.TokenExchange(ctx, user.AccessToken, audience)
		if err == nil && tokens.AccessToken != "" {
			return tokens.AccessToken, nil
		}
	}
	if p.fallback == nil {
		return "", fmt.Errorf("token exchange unavailable and no fallback configured")
	}
	return p.fallback.Sign(audience, user)
}

type FallbackSigner struct {
	issuer string
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewFallbackSigner(issuer string, secret string, ttl time.Duration) *FallbackSigner {
	return &FallbackSigner{
		issuer: issuer,
		secret: []byte(secret),
		ttl:    ttl,
		now:    time.Now,
	}
}

func (s *FallbackSigner) Sign(audience string, user auth.Claims) (string, error) {
	now := s.now()
	claims := jwt.MapClaims{
		"iss":          s.issuer,
		"sub":          user.Subject,
		"email":        user.Email,
		"scope":        user.Scope,
		"access_token": user.AccessToken,
		"aud":          audience,
		"iat":          now.Unix(),
		"exp":          now.Add(s.ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}
