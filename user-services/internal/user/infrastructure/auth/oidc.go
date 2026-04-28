package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

type OIDCVerifierConfig struct {
	IssuerURL       string
	Audience        string
	RefreshInterval time.Duration
	HTTPTimeout     time.Duration
}

type OIDCVerifier struct {
	issuerURL string
	audience  string

	httpClient *http.Client

	mu   sync.RWMutex
	jwks *JWKS
}

func NewOIDCVerifier(ctx context.Context, cfg OIDCVerifierConfig) (*OIDCVerifier, error) {
	issuer := strings.TrimRight(strings.TrimSpace(cfg.IssuerURL), "/")
	if issuer == "" {
		return nil, errors.New("issuer url is empty")
	}

	timeout := cfg.HTTPTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	v := &OIDCVerifier{
		issuerURL: issuer,
		audience:  strings.TrimSpace(cfg.Audience),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}

	if err := v.refresh(ctx); err != nil {
		return nil, err
	}

	interval := cfg.RefreshInterval
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	go v.refreshLoop(ctx, interval)

	return v, nil
}

func (v *OIDCVerifier) refreshLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = v.refresh(ctx)
		}
	}
}

type oidcDiscovery struct {
	Issuer  string `json:"issuer"`
	JWKSURI string `json:"jwks_uri"`
}

func (v *OIDCVerifier) refresh(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.issuerURL+"/.well-known/openid-configuration", nil)
	if err != nil {
		return err
	}
	resp, err := v.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("oidc discovery failed: %s", resp.Status)
	}

	var disc oidcDiscovery
	if err := json.NewDecoder(resp.Body).Decode(&disc); err != nil {
		return err
	}
	if strings.TrimRight(disc.Issuer, "/") != v.issuerURL {
		return fmt.Errorf("issuer mismatch: discovery=%q config=%q", disc.Issuer, v.issuerURL)
	}
	if disc.JWKSURI == "" {
		return errors.New("oidc discovery missing jwks_uri")
	}

	jwks, err := fetchJWKS(ctx, v.httpClient, disc.JWKSURI)
	if err != nil {
		return err
	}

	v.mu.Lock()
	v.jwks = jwks
	v.mu.Unlock()
	return nil
}

func (v *OIDCVerifier) VerifyAccessToken(ctx context.Context, raw string) (*VerifiedToken, error) {
	v.mu.RLock()
	jwks := v.jwks
	v.mu.RUnlock()
	if jwks == nil {
		return nil, errors.New("jwks not loaded")
	}

	vt, err := VerifyJWT(raw, VerifyJWTConfig{
		Issuer:   v.issuerURL,
		Audience: v.audience,
		JWKS:     jwks,
		Now:      time.Now(),
	})
	if err == nil {
		return vt, nil
	}

	if errors.Is(err, ErrNoMatchingKey) {
		_ = v.refresh(ctx)
		v.mu.RLock()
		jwks = v.jwks
		v.mu.RUnlock()
		if jwks == nil {
			return nil, err
		}
		return VerifyJWT(raw, VerifyJWTConfig{
			Issuer:   v.issuerURL,
			Audience: v.audience,
			JWKS:     jwks,
			Now:      time.Now(),
		})
	}
	return nil, err
}
