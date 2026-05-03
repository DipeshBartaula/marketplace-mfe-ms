package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Port                  string
	OIDCIssuerURL         string
	OIDCAudience          string
	ProfileServiceBaseURL string
	HTTPClientTimeout     time.Duration
	Version               string
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		Port:                  getOrDefault("PORT", "8080"),
		OIDCIssuerURL:         strings.TrimSpace(os.Getenv("OIDC_ISSUER_URL")),
		OIDCAudience:          strings.TrimSpace(os.Getenv("OIDC_AUDIENCE")),
		ProfileServiceBaseURL: strings.TrimSpace(os.Getenv("PROFILE_SERVICE_BASE_URL")),
		Version:               getOrDefault("APP_VERSION", "dev"),
	}

	timeoutRaw := getOrDefault("HTTP_CLIENT_TIMEOUT", "5s")
	timeout, err := time.ParseDuration(timeoutRaw)
	if err != nil {
		return Config{}, fmt.Errorf("invalid HTTP_CLIENT_TIMEOUT: %w", err)
	}
	cfg.HTTPClientTimeout = timeout

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	missing := make([]string, 0, 3)

	if strings.TrimSpace(c.OIDCIssuerURL) == "" {
		missing = append(missing, "OIDC_ISSUER_URL")
	}
	if strings.TrimSpace(c.OIDCAudience) == "" {
		missing = append(missing, "OIDC_AUDIENCE")
	}
	if strings.TrimSpace(c.ProfileServiceBaseURL) == "" {
		missing = append(missing, "PROFILE_SERVICE_BASE_URL")
	}
	if strings.TrimSpace(c.Port) == "" {
		missing = append(missing, "PORT")
	}
	if c.HTTPClientTimeout <= 0 {
		return fmt.Errorf("HTTP_CLIENT_TIMEOUT must be greater than 0")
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
