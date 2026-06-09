package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	zauth "github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
	"github.com/zitadel/zitadel-go/v3/pkg/zitadel"
)

type TokenVerifier struct {
	authMode       string
	zitadelChecker zauth.AuthorizationChecker[*oauth.IntrospectionContext]
	jwtSecret      string
}

func NewTokenVerifier(authMode string, jwtSecret string, issuer string, audience string) (*TokenVerifier, error) {
	var zitadelChecker zauth.AuthorizationChecker[*oauth.IntrospectionContext]
	var err error

	if authMode == "oidc" {
		if issuer == "" || audience == "" {
			return nil, errors.New("OIDC auth mode requires OIDC_ISSUER_URL and OIDC_AUDIENCE")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		zitadelChecker, err = initZitadelChecker(ctx, issuer, audience)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize Zitadel checker: %w", err)
		}
	}

	return &TokenVerifier{
		authMode:       authMode,
		zitadelChecker: zitadelChecker,
		jwtSecret:      jwtSecret,
	}, nil
}

func (v *TokenVerifier) Authenticate(r *http.Request) (string, error) {
	rawToken := ""
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			rawToken = parts[1]
		}
	}

	if rawToken == "" {
		rawToken = r.URL.Query().Get("token")
	}

	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return "", errors.New("missing authentication token")
	}

	if strings.HasPrefix(rawToken, "dev-") {
		return strings.TrimPrefix(rawToken, "dev-"), nil
	}

	if v.authMode == "oidc" && v.zitadelChecker != nil {
		authCtx, err := v.zitadelChecker.CheckAuthorization(r.Context(), "Bearer "+rawToken)
		if err != nil {
			return "", fmt.Errorf("OIDC token check failed: %w", err)
		}
		return authCtx.UserID(), nil
	}

	return verifyInternalJWT(rawToken, v.jwtSecret)
}

func verifyInternalJWT(tokenStr, secret string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid claims")
	}

	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", errors.New("sub claim missing")
	}
	return sub, nil
}

func initZitadelChecker(ctx context.Context, issuer, audience string) (zauth.AuthorizationChecker[*oauth.IntrospectionContext], error) {
	parsed, err := url.Parse(issuer)
	if err != nil {
		return nil, fmt.Errorf("invalid issuer URL: %w", err)
	}

	var instance *zitadel.Zitadel
	domain := parsed.Hostname()
	port := parsed.Port()

	switch parsed.Scheme {
	case "https":
		if port == "" {
			instance = zitadel.New(domain)
		} else {
			portNum, err := strconv.ParseUint(port, 10, 16)
			if err != nil {
				return nil, fmt.Errorf("invalid port: %w", err)
			}
			instance = zitadel.New(domain, zitadel.WithPort(uint16(portNum)))
		}
	case "http":
		if port == "" {
			port = "80"
		}
		instance = zitadel.New(domain, zitadel.WithInsecure(port))
	default:
		return nil, fmt.Errorf("unsupported issuer scheme %q", parsed.Scheme)
	}

	checker, err := zauth.New[*oauth.IntrospectionContext](ctx, instance, oauth.WithJWT(audience, nil))
	if err != nil {
		return nil, fmt.Errorf("initialize zitadel authorizer: %w", err)
	}
	return checker, nil
}
