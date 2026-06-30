package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadFromEnvSuccess(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_CLIENT_ID", "bff-client")
	t.Setenv("OIDC_CLIENT_SECRET", "secret")
	t.Setenv("OIDC_TOKEN_AUTH_METHOD", "client_secret_post")
	t.Setenv("OIDC_REDIRECT_URL", "http://localhost:8080/auth/callback")
	t.Setenv("OIDC_POST_LOGOUT_REDIRECT_URL", "http://localhost:7000/")
	t.Setenv("OIDC_STATE_SIGNING_SECRET", "oidc-state-secret")
	t.Setenv("PROFILE_SERVICE_BASE_URL", "http://localhost:9090")
	t.Setenv("LISTING_SERVICE_BASE_URL", "http://localhost:8000")
	t.Setenv("CHAT_SERVICE_BASE_URL", "http://localhost:8082")
	t.Setenv("INTERNAL_JWT_SECRET", "internal-secret")
	t.Setenv("PORT", "8090")
	t.Setenv("HTTP_CLIENT_TIMEOUT", "3s")
	t.Setenv("SESSION_IDLE_TTL", "15m")
	t.Setenv("SESSION_ABSOLUTE_TTL", "48h")
	t.Setenv("SESSION_COOKIE_SECURE", "false")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("REDIS_DB", "2")
	t.Setenv("ALLOWED_ORIGINS", "http://localhost:7000,http://localhost:7001")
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
	if cfg.SessionIdleTTL != 15*time.Minute {
		t.Fatalf("expected idle ttl 15m, got %s", cfg.SessionIdleTTL)
	}
	if cfg.SessionAbsoluteTTL != 48*time.Hour {
		t.Fatalf("expected absolute ttl 48h, got %s", cfg.SessionAbsoluteTTL)
	}
	if cfg.SessionCookieSecure {
		t.Fatal("expected secure cookie false")
	}
	if cfg.RedisDB != 2 {
		t.Fatalf("expected redis db 2, got %d", cfg.RedisDB)
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Fatalf("expected 2 allowed origins, got %d", len(cfg.AllowedOrigins))
	}
	if cfg.Version != "1.2.3" {
		t.Fatalf("expected version 1.2.3, got %s", cfg.Version)
	}
	if cfg.OIDCStateSigningSecret != "oidc-state-secret" {
		t.Fatalf("expected OIDC state secret to be loaded")
	}
	if cfg.OIDCTokenAuthMethod != "client_secret_post" {
		t.Fatalf("expected OIDC token auth method client_secret_post, got %s", cfg.OIDCTokenAuthMethod)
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
	t.Setenv("OIDC_CLIENT_ID", "bff-client")
	t.Setenv("OIDC_CLIENT_SECRET", "secret")
	t.Setenv("OIDC_TOKEN_AUTH_METHOD", "client_secret_post")
	t.Setenv("OIDC_REDIRECT_URL", "http://localhost:8080/auth/callback")
	t.Setenv("OIDC_POST_LOGOUT_REDIRECT_URL", "http://localhost:7000/")
	t.Setenv("OIDC_STATE_SIGNING_SECRET", "oidc-state-secret")
	t.Setenv("PROFILE_SERVICE_BASE_URL", "http://localhost:9090")
	t.Setenv("LISTING_SERVICE_BASE_URL", "http://localhost:8000")
	t.Setenv("CHAT_SERVICE_BASE_URL", "http://localhost:8082")
	t.Setenv("INTERNAL_JWT_SECRET", "internal-secret")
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
		"OIDC_CLIENT_ID",
		"OIDC_CLIENT_SECRET",
		"OIDC_TOKEN_AUTH_METHOD",
		"OIDC_PRIVATE_KEY",
		"OIDC_PRIVATE_KEY_ID",
		"OIDC_REDIRECT_URL",
		"OIDC_POST_LOGOUT_REDIRECT_URL",
		"OIDC_STATE_SIGNING_SECRET",
		"OIDC_SCOPE",
		"PROFILE_SERVICE_BASE_URL",
		"PROFILE_SERVICE_AUDIENCE",
		"LISTING_SERVICE_BASE_URL",
		"CHAT_SERVICE_BASE_URL",
		"PORT",
		"HTTP_CLIENT_TIMEOUT",
		"SESSION_IDLE_TTL",
		"SESSION_ABSOLUTE_TTL",
		"SESSION_COOKIE_SECURE",
		"REDIS_ADDR",
		"REDIS_PASSWORD",
		"REDIS_DB",
		"INTERNAL_JWT_ISSUER",
		"INTERNAL_JWT_SECRET",
		"ALLOWED_ORIGINS",
		"DEFAULT_RETURN_TO",
		"APP_VERSION",
	}
	for _, key := range keys {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("failed to clear env %s: %v", key, err)
		}
	}
}

func TestLoadFromEnvPrivateKeyJWTRequiresPrivateKeyConfig(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_CLIENT_ID", "bff-client")
	t.Setenv("OIDC_TOKEN_AUTH_METHOD", "private_key_jwt")
	t.Setenv("OIDC_REDIRECT_URL", "http://localhost:8080/auth/callback")
	t.Setenv("OIDC_POST_LOGOUT_REDIRECT_URL", "http://localhost:7000/")
	t.Setenv("OIDC_STATE_SIGNING_SECRET", "oidc-state-secret")
	t.Setenv("PROFILE_SERVICE_BASE_URL", "http://localhost:9090")
	t.Setenv("LISTING_SERVICE_BASE_URL", "http://localhost:8000")
	t.Setenv("CHAT_SERVICE_BASE_URL", "http://localhost:8082")
	t.Setenv("INTERNAL_JWT_SECRET", "internal-secret")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error for missing private key config")
	}
}

func TestLoadFromEnvPrivateKeyJWTSuccess(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_CLIENT_ID", "bff-client")
	t.Setenv("OIDC_TOKEN_AUTH_METHOD", "private_key_jwt")
	t.Setenv("OIDC_PRIVATE_KEY_ID", "key-id-1")
	t.Setenv("OIDC_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\\nabc\\n-----END PRIVATE KEY-----")
	t.Setenv("OIDC_REDIRECT_URL", "http://localhost:8080/auth/callback")
	t.Setenv("OIDC_POST_LOGOUT_REDIRECT_URL", "http://localhost:7000/")
	t.Setenv("OIDC_STATE_SIGNING_SECRET", "oidc-state-secret")
	t.Setenv("PROFILE_SERVICE_BASE_URL", "http://localhost:9090")
	t.Setenv("LISTING_SERVICE_BASE_URL", "http://localhost:8000")
	t.Setenv("CHAT_SERVICE_BASE_URL", "http://localhost:8082")
	t.Setenv("INTERNAL_JWT_SECRET", "internal-secret")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if cfg.OIDCPrivateKeyID != "key-id-1" {
		t.Fatalf("expected key id key-id-1, got %s", cfg.OIDCPrivateKeyID)
	}
	if cfg.OIDCPrivateKey != "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----" {
		t.Fatalf("expected normalized private key newlines, got %q", cfg.OIDCPrivateKey)
	}
}

func TestLoadFromEnvInvalidTokenAuthMethod(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_CLIENT_ID", "bff-client")
	t.Setenv("OIDC_CLIENT_SECRET", "secret")
	t.Setenv("OIDC_TOKEN_AUTH_METHOD", "unknown_method")
	t.Setenv("OIDC_REDIRECT_URL", "http://localhost:8080/auth/callback")
	t.Setenv("OIDC_POST_LOGOUT_REDIRECT_URL", "http://localhost:7000/")
	t.Setenv("OIDC_STATE_SIGNING_SECRET", "oidc-state-secret")
	t.Setenv("PROFILE_SERVICE_BASE_URL", "http://localhost:9090")
	t.Setenv("LISTING_SERVICE_BASE_URL", "http://localhost:8000")
	t.Setenv("CHAT_SERVICE_BASE_URL", "http://localhost:8082")
	t.Setenv("INTERNAL_JWT_SECRET", "internal-secret")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error for invalid token auth method")
	}
}

func TestLoadFromEnvClientSecretPostRequiresSecret(t *testing.T) {
	t.Setenv("OIDC_ISSUER_URL", "https://issuer.example.com")
	t.Setenv("OIDC_CLIENT_ID", "bff-client")
	t.Setenv("OIDC_TOKEN_AUTH_METHOD", "client_secret_post")
	t.Setenv("OIDC_REDIRECT_URL", "http://localhost:8080/auth/callback")
	t.Setenv("OIDC_POST_LOGOUT_REDIRECT_URL", "http://localhost:7000/")
	t.Setenv("OIDC_STATE_SIGNING_SECRET", "oidc-state-secret")
	t.Setenv("PROFILE_SERVICE_BASE_URL", "http://localhost:9090")
	t.Setenv("LISTING_SERVICE_BASE_URL", "http://localhost:8000")
	t.Setenv("CHAT_SERVICE_BASE_URL", "http://localhost:8082")
	t.Setenv("INTERNAL_JWT_SECRET", "internal-secret")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("expected error for missing client secret")
	}
}
