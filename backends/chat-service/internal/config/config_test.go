package config

import (
	"os"
	"testing"
)

func TestLoadFromEnv(t *testing.T) {
	os.Setenv("PORT", "9999")
	os.Setenv("DATABASE_URL", "test_chat.db")
	os.Setenv("AUTH_MODE", "oidc")
	os.Setenv("WS_ALLOW_ALL_ORIGINS", "false")
	os.Setenv("ALLOWED_ORIGINS", "http://localhost:5000, http://localhost:6000 ")

	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("AUTH_MODE")
		os.Unsetenv("WS_ALLOW_ALL_ORIGINS")
		os.Unsetenv("ALLOWED_ORIGINS")
	}()

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() failed: %v", err)
	}

	if cfg.Port != "9999" {
		t.Errorf("expected Port=9999, got %s", cfg.Port)
	}
	if cfg.DatabaseURL != "test_chat.db" {
		t.Errorf("expected DatabaseURL=test_chat.db, got %s", cfg.DatabaseURL)
	}
	if cfg.AuthMode != "oidc" {
		t.Errorf("expected AuthMode=oidc, got %s", cfg.AuthMode)
	}
	if cfg.AllowAllOrigins {
		t.Errorf("expected AllowAllOrigins=false, got true")
	}
	if len(cfg.AllowedOrigins) != 2 || cfg.AllowedOrigins[0] != "http://localhost:5000" || cfg.AllowedOrigins[1] != "http://localhost:6000" {
		t.Errorf("unexpected AllowedOrigins: %v", cfg.AllowedOrigins)
	}
}

func TestLoadFromEnvRequiresInternalJWTSecretForInternalMode(t *testing.T) {
	os.Setenv("PORT", "9999")
	os.Setenv("AUTH_MODE", "internal")
	os.Unsetenv("INTERNAL_JWT_SECRET")

	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("AUTH_MODE")
	}()

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected LoadFromEnv to fail without INTERNAL_JWT_SECRET in internal mode")
	}
}
