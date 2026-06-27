package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port                      string
	OIDCIssuerURL             string
	OIDCClientID              string
	OIDCClientSecret          string
	OIDCTokenAuthMethod       string
	OIDCPrivateKey            string
	OIDCPrivateKeyID          string
	OIDCRedirectURL           string
	OIDCPostLogoutRedirectURL string
	OIDCScope                 string
	OIDCStateSigningSecret    string
	ZitadelAPIBaseURL         string
	ZitadelServiceUserPAT     string
	ProfileServiceBaseURL     string
	ProfileServiceAudience    string
	ListingServiceBaseURL     string
	HTTPClientTimeout         time.Duration
	SessionIdleTTL            time.Duration
	SessionAbsoluteTTL        time.Duration
	SessionCookieSecure       bool
	AllowedOrigins            []string
	RedisAddr                 string
	RedisPassword             string
	RedisDB                   int
	InternalJWTIssuer         string
	InternalJWTSecret         string
	DefaultReturnTo           string
	Version                   string
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		Port:                      getOrDefault("PORT", "8080"),
		OIDCIssuerURL:             strings.TrimSpace(os.Getenv("OIDC_ISSUER_URL")),
		OIDCClientID:              strings.TrimSpace(os.Getenv("OIDC_CLIENT_ID")),
		OIDCClientSecret:          strings.TrimSpace(os.Getenv("OIDC_CLIENT_SECRET")),
		OIDCTokenAuthMethod:       getOrDefault("OIDC_TOKEN_AUTH_METHOD", "client_secret_post"),
		OIDCPrivateKey:            normalizePrivateKeyEnv(strings.TrimSpace(os.Getenv("OIDC_PRIVATE_KEY"))),
		OIDCPrivateKeyID:          strings.TrimSpace(os.Getenv("OIDC_PRIVATE_KEY_ID")),
		OIDCRedirectURL:           strings.TrimSpace(os.Getenv("OIDC_REDIRECT_URL")),
		OIDCPostLogoutRedirectURL: strings.TrimSpace(os.Getenv("OIDC_POST_LOGOUT_REDIRECT_URL")),
		OIDCScope:                 getOrDefault("OIDC_SCOPE", "openid profile email offline_access urn:zitadel:iam:org:project:id:zitadel:aud"),
		OIDCStateSigningSecret:    strings.TrimSpace(os.Getenv("OIDC_STATE_SIGNING_SECRET")),
		ZitadelAPIBaseURL:         strings.TrimSpace(os.Getenv("ZITADEL_API_BASE_URL")),
		ZitadelServiceUserPAT:     strings.TrimSpace(os.Getenv("ZITADEL_SERVICE_USER_PAT")),
		ProfileServiceBaseURL:     strings.TrimSpace(os.Getenv("PROFILE_SERVICE_BASE_URL")),
		ProfileServiceAudience:    getOrDefault("PROFILE_SERVICE_AUDIENCE", "profile-service"),
		ListingServiceBaseURL:     strings.TrimSpace(os.Getenv("LISTING_SERVICE_BASE_URL")),
		Version:                   getOrDefault("APP_VERSION", "dev"),
		RedisAddr:                 getOrDefault("REDIS_ADDR", "localhost:6379"),
		RedisPassword:             os.Getenv("REDIS_PASSWORD"),
		InternalJWTIssuer:         getOrDefault("INTERNAL_JWT_ISSUER", "bff"),
		InternalJWTSecret:         strings.TrimSpace(os.Getenv("INTERNAL_JWT_SECRET")),
		DefaultReturnTo:           getOrDefault("DEFAULT_RETURN_TO", "/listings"),
	}

	httpTimeout, err := time.ParseDuration(getOrDefault("HTTP_CLIENT_TIMEOUT", "5s"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid HTTP_CLIENT_TIMEOUT: %w", err)
	}
	cfg.HTTPClientTimeout = httpTimeout

	idleTTL, err := time.ParseDuration(getOrDefault("SESSION_IDLE_TTL", "30m"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid SESSION_IDLE_TTL: %w", err)
	}
	cfg.SessionIdleTTL = idleTTL

	absoluteTTL, err := time.ParseDuration(getOrDefault("SESSION_ABSOLUTE_TTL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid SESSION_ABSOLUTE_TTL: %w", err)
	}
	cfg.SessionAbsoluteTTL = absoluteTTL

	cfg.SessionCookieSecure = parseBool(getOrDefault("SESSION_COOKIE_SECURE", "true"))

	redisDBRaw := getOrDefault("REDIS_DB", "0")
	redisDB, err := strconv.Atoi(redisDBRaw)
	if err != nil {
		return Config{}, fmt.Errorf("invalid REDIS_DB: %w", err)
	}
	cfg.RedisDB = redisDB

	cfg.AllowedOrigins = parseCSV(getOrDefault("ALLOWED_ORIGINS", "http://localhost:7000,http://localhost:7001,http://localhost:7002,http://localhost:7003"))

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	missing := make([]string, 0, 10)

	if strings.TrimSpace(c.Port) == "" {
		missing = append(missing, "PORT")
	}
	if strings.TrimSpace(c.OIDCIssuerURL) == "" {
		missing = append(missing, "OIDC_ISSUER_URL")
	}
	if strings.TrimSpace(c.OIDCClientID) == "" {
		missing = append(missing, "OIDC_CLIENT_ID")
	}
	if strings.TrimSpace(c.OIDCRedirectURL) == "" {
		missing = append(missing, "OIDC_REDIRECT_URL")
	}
	if strings.TrimSpace(c.OIDCPostLogoutRedirectURL) == "" {
		missing = append(missing, "OIDC_POST_LOGOUT_REDIRECT_URL")
	}
	if strings.TrimSpace(c.OIDCStateSigningSecret) == "" {
		missing = append(missing, "OIDC_STATE_SIGNING_SECRET")
	}
	if strings.TrimSpace(c.ProfileServiceBaseURL) == "" {
		missing = append(missing, "PROFILE_SERVICE_BASE_URL")
	}
	if strings.TrimSpace(c.ListingServiceBaseURL) == "" {
		missing = append(missing, "LISTING_SERVICE_BASE_URL")
	}
	if strings.TrimSpace(c.RedisAddr) == "" {
		missing = append(missing, "REDIS_ADDR")
	}
	if strings.TrimSpace(c.InternalJWTSecret) == "" {
		missing = append(missing, "INTERNAL_JWT_SECRET")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	switch strings.TrimSpace(c.OIDCTokenAuthMethod) {
	case "client_secret_post":
		if strings.TrimSpace(c.OIDCClientSecret) == "" {
			return fmt.Errorf("OIDC_CLIENT_SECRET is required when OIDC_TOKEN_AUTH_METHOD=client_secret_post")
		}
	case "private_key_jwt":
		if strings.TrimSpace(c.OIDCPrivateKeyID) == "" {
			return fmt.Errorf("OIDC_PRIVATE_KEY_ID is required when OIDC_TOKEN_AUTH_METHOD=private_key_jwt")
		}
		if strings.TrimSpace(c.OIDCPrivateKey) == "" {
			return fmt.Errorf("OIDC_PRIVATE_KEY is required when OIDC_TOKEN_AUTH_METHOD=private_key_jwt")
		}
	default:
		return fmt.Errorf("invalid OIDC_TOKEN_AUTH_METHOD: %s", c.OIDCTokenAuthMethod)
	}
	if c.HTTPClientTimeout <= 0 {
		return fmt.Errorf("HTTP_CLIENT_TIMEOUT must be greater than 0")
	}
	if c.SessionIdleTTL <= 0 {
		return fmt.Errorf("SESSION_IDLE_TTL must be greater than 0")
	}
	if c.SessionAbsoluteTTL <= 0 {
		return fmt.Errorf("SESSION_ABSOLUTE_TTL must be greater than 0")
	}
	if c.SessionAbsoluteTTL < c.SessionIdleTTL {
		return fmt.Errorf("SESSION_ABSOLUTE_TTL must be >= SESSION_IDLE_TTL")
	}
	if len(c.AllowedOrigins) == 0 {
		return fmt.Errorf("ALLOWED_ORIGINS must not be empty")
	}
	if strings.TrimSpace(c.ZitadelAPIBaseURL) == "" {
		c.ZitadelAPIBaseURL = strings.TrimRight(strings.TrimSpace(c.OIDCIssuerURL), "/")
	}

	return nil
}

func parseBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}

func parseCSV(v string) []string {
	items := strings.Split(v, ",")
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}

func getOrDefault(key string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func normalizePrivateKeyEnv(raw string) string {
	normalized := strings.ReplaceAll(raw, "\\n", "\n")
	return strings.TrimSpace(normalized)
}
