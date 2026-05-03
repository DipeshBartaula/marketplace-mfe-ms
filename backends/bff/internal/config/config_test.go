package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadFromEnvSuccess(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_AUDIENCE", "bff-api")
	t.Setenv("PROFILE_SERVICE_BASE_URL", "http://localhost:9090")
	t.Setenv("PORT", "8090")
	t.Setenv("HTTP_CLIENT_TIMEOUT", "3s")
	t.Setenv("APP_VERSION", "1.2.3")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() returned error: %v", err)
	}

	if cfg.Port != "8090" {
		t.Fatalf("expected port 8090, got %s", cfg.Port)
	}
	if cfg.HTTPClientTimeout != 3*time.Second {
		t.Fatalf("expected timeout 3s, got %s", cfg.HTTPClientTimeout)
	}
	if cfg.Version != "1.2.3" {
		t.Fatalf("expected version 1.2.3, got %s", cfg.Version)
	}
}

func TestLoadFromEnvMissingRequired(t *testing.T) {
	clearRelevantEnv(t)

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error for missing required env vars")
	}
}

func TestLoadFromEnvInvalidDuration(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_AUDIENCE", "bff-api")
	t.Setenv("PROFILE_SERVICE_BASE_URL", "http://localhost:9090")
	t.Setenv("HTTP_CLIENT_TIMEOUT", "invalid")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error for invalid duration")
	}
}

func clearRelevantEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"OIDC_ISSUER_URL",
		"OIDC_AUDIENCE",
		"PROFILE_SERVICE_BASE_URL",
		"PORT",
		"HTTP_CLIENT_TIMEOUT",
		"APP_VERSION",
	}
	for _, key := range keys {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("failed to clear env %s: %v", key, err)
		}
	}
}
