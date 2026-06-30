package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const defaultAllowedOrigins = "http://localhost:7000,http://localhost:7001,http://localhost:7002,http://localhost:7003"

type Config struct {
	Port              string
	DatabaseURL       string
	AuthMode          string
	OIDCIssuerURL     string
	OIDCAudience      string
	InternalJWTSecret string
	AllowAllOrigins   bool
	AllowedOrigins    []string
	Version           string
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		Port:              getOrDefault("PORT", "8082"),
		DatabaseURL:       getOrDefault("DATABASE_URL", "chat.db"),
		AuthMode:          getOrDefault("AUTH_MODE", "internal"),
		OIDCIssuerURL:     getOrDefault("OIDC_ISSUER_URL", "https://mfe-dsecce.eu1.zitadel.cloud/"),
		OIDCAudience:      getOrDefault("OIDC_AUDIENCE", ""),
		InternalJWTSecret: strings.TrimSpace(os.Getenv("INTERNAL_JWT_SECRET")),
		AllowAllOrigins:   parseBool("WS_ALLOW_ALL_ORIGINS", true),
		AllowedOrigins:    parseCSV(getOrDefault("ALLOWED_ORIGINS", defaultAllowedOrigins)),
		Version:           getOrDefault("APP_VERSION", "dev"),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Port) == "" {
		return fmt.Errorf("missing required environment variable: PORT")
	}
	switch strings.TrimSpace(c.AuthMode) {
	case "internal":
		if strings.TrimSpace(c.InternalJWTSecret) == "" {
			return fmt.Errorf("missing required environment variable: INTERNAL_JWT_SECRET")
		}
	case "oidc":
	default:
		return fmt.Errorf("invalid AUTH_MODE: %s", c.AuthMode)
	}
	return nil
}

func getOrDefault(key string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func parseCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		values = append(values, strings.TrimRight(value, "/"))
	}
	return values
}

func parseBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}
