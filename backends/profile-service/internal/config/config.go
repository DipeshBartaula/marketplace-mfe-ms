package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port          string
	OIDCIssuerURL string
	OIDCAudience  string
	Version       string
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		Port:          getOrDefault("PORT", "8081"),
		OIDCIssuerURL: strings.TrimSpace(os.Getenv("OIDC_ISSUER_URL")),
		OIDCAudience:  strings.TrimSpace(os.Getenv("OIDC_AUDIENCE")),
		Version:       getOrDefault("APP_VERSION", "dev"),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	missing := make([]string, 0, 2)
	if c.OIDCIssuerURL == "" {
		missing = append(missing, "OIDC_ISSUER_URL")
	}
	if c.OIDCAudience == "" {
		missing = append(missing, "OIDC_AUDIENCE")
	}
	if strings.TrimSpace(c.Port) == "" {
		missing = append(missing, "PORT")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	return nil
}

func getOrDefault(key string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
