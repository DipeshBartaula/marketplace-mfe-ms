package config

import "testing"

func TestLoadFromEnvDefaults(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_AUDIENCE", "profile-api")
	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}
	if cfg.Port != "8081" {
		t.Fatalf("expected default port 8081, got %s", cfg.Port)
	}
}

func TestLoadFromEnvMissingRequired(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "")
	t.Setenv("OIDC_AUDIENCE", "")
	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error for missing env")
	}
}
