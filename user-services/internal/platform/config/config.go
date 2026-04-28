package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port                int
	IssuerURL           string
	Audience            string
	AdminScope          string
	SQLitePath          string
	JWKSRefreshInterval time.Duration

	ZitadelServiceClientID     string
	ZitadelServiceClientSecret string
	ZitadelServiceScopes       []string
}

func FromEnv() (Config, error) {
	var cfg Config

	cfg.Port = envInt("PORT", 8081)
	cfg.IssuerURL = strings.TrimSpace(os.Getenv("ISSUER_URL"))
	cfg.Audience = strings.TrimSpace(os.Getenv("AUDIENCE"))
	cfg.AdminScope = envString("ADMIN_SCOPE", "user-service:admin")
	cfg.SQLitePath = envString("SQLITE_PATH", "./data/user-service.db")
	cfg.JWKSRefreshInterval = envDuration("JWKS_REFRESH_INTERVAL", 15*time.Minute)

	cfg.ZitadelServiceClientID = strings.TrimSpace(os.Getenv("ZITADEL_SERVICE_CLIENT_ID"))
	cfg.ZitadelServiceClientSecret = strings.TrimSpace(os.Getenv("ZITADEL_SERVICE_CLIENT_SECRET"))
	cfg.ZitadelServiceScopes = splitScopes(envString("ZITADEL_SERVICE_SCOPES", "openid profile urn:zitadel:iam:org:project:id:zitadel:aud"))

	if cfg.IssuerURL == "" {
		return Config{}, errors.New("missing ISSUER_URL")
	}
	return cfg, nil
}

func splitScopes(raw string) []string {
	fields := strings.Fields(raw)
	out := make([]string, 0, len(fields))
	seen := map[string]bool{}
	for _, f := range fields {
		if f == "" {
			continue
		}
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}

func envString(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func envDuration(key string, def time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}
