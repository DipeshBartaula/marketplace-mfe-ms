package config

import "testing"

func TestLoadFromEnvDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("ALLOWED_ORIGINS", "")
	t.Setenv("WS_ALLOW_ALL_ORIGINS", "")
	t.Setenv("APP_VERSION", "")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.Port != "8082" {
		t.Fatalf("expected default port 8082, got %q", cfg.Port)
	}

	if len(cfg.AllowedOrigins) != 4 {
		t.Fatalf("expected 4 default origins, got %d", len(cfg.AllowedOrigins))
	}

	if cfg.AllowAllOrigins {
		t.Fatal("expected AllowAllOrigins to default to false")
	}

	if cfg.Version != "dev" {
		t.Fatalf("expected default version dev, got %q", cfg.Version)
	}
}

func TestLoadFromEnvParsesCustomOrigins(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("ALLOWED_ORIGINS", "http://localhost:3000, https://example.com/")
	t.Setenv("WS_ALLOW_ALL_ORIGINS", "true")
	t.Setenv("APP_VERSION", "1.2.3")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.Port != "9000" {
		t.Fatalf("expected port 9000, got %q", cfg.Port)
	}

	if got, want := len(cfg.AllowedOrigins), 2; got != want {
		t.Fatalf("expected %d origins, got %d", want, got)
	}

	if cfg.AllowedOrigins[1] != "https://example.com" {
		t.Fatalf("expected trailing slash to be trimmed, got %q", cfg.AllowedOrigins[1])
	}

	if !cfg.AllowAllOrigins {
		t.Fatal("expected AllowAllOrigins to be true")
	}

	if cfg.Version != "1.2.3" {
		t.Fatalf("expected version 1.2.3, got %q", cfg.Version)
	}
}
