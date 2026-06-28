package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port                string
	AuthMode            string
	OIDCIssuerURL       string
	OIDCAudience        string
	InternalJWTIssuer   string
	InternalJWTAudience string
	InternalJWTSecret   string
	ZitadelAPIBaseURL   string
	ZitadelServiceUserPAT string
	Version             string
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		Port:                  getOrDefault("PORT", "8081"),
		AuthMode:              getOrDefault("AUTH_MODE", "internal"),
		OIDCIssuerURL:         strings.TrimSpace(os.Getenv("OIDC_ISSUER_URL")),
		OIDCAudience:          strings.TrimSpace(os.Getenv("OIDC_AUDIENCE")),
		InternalJWTIssuer:     getOrDefault("INTERNAL_JWT_ISSUER", "bff"),
		InternalJWTAudience:   getOrDefault("INTERNAL_JWT_AUDIENCE", "profile-service"),
		InternalJWTSecret:     strings.TrimSpace(os.Getenv("INTERNAL_JWT_SECRET")),
		ZitadelAPIBaseURL:     strings.TrimSpace(os.Getenv("ZITADEL_API_BASE_URL")),
		ZitadelServiceUserPAT: strings.TrimSpace(os.Getenv("ZITADEL_SERVICE_USER_PAT")),
		Version:               getOrDefault("APP_VERSION", "dev"),
	}
	if cfg.ZitadelAPIBaseURL == "" {
		cfg.ZitadelAPIBaseURL = cfg.OIDCIssuerURL
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	missing := make([]string, 0, 3)
	if strings.TrimSpace(c.Port) == "" {
		missing = append(missing, "PORT")
	}
	mode := strings.ToLower(strings.TrimSpace(c.AuthMode))
	switch mode {
	case "internal":
		if strings.TrimSpace(c.InternalJWTSecret) == "" {
			missing = append(missing, "INTERNAL_JWT_SECRET")
		}
	case "oidc":
		if c.OIDCIssuerURL == "" {
			missing = append(missing, "OIDC_ISSUER_URL")
		}
		if c.OIDCAudience == "" {
			missing = append(missing, "OIDC_AUDIENCE")
		}
	default:
		return fmt.Errorf("AUTH_MODE must be 'internal' or 'oidc'")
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
