package config

import "testing"

func TestLoadFromEnvDefaults(t *testing.T) {
	t.Setenv("INTERNAL_JWT_SECRET", "secret")
	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}
	if cfg.Port != "8081" {
		t.Fatalf("expected default port 8081, got %s", cfg.Port)
	}
	if cfg.AuthMode != "internal" {
		t.Fatalf("expected auth mode internal, got %s", cfg.AuthMode)
	}
}

func TestLoadFromEnvMissingRequired(t *testing.T) {
	t.Setenv("AUTH_MODE", "internal")
	t.Setenv("INTERNAL_JWT_SECRET", "")
	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error for missing env")
	}
}

func TestLoadFromEnvOIDCMode(t *testing.T) {
	t.Setenv("AUTH_MODE", "oidc")
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_AUDIENCE", "profile-api")
	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}
	if cfg.AuthMode != "oidc" {
		t.Fatalf("expected oidc mode, got %s", cfg.AuthMode)
	}
}
