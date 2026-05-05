package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	zauth "github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
	"github.com/zitadel/zitadel-go/v3/pkg/zitadel"
)

var ErrTokenValidation = errors.New("token validation failed")

type Verifier struct {
	authorizer zauth.AuthorizationChecker[*oauth.IntrospectionContext]
}

func NewVerifier(ctx context.Context, issuer string, audience string, httpClient *http.Client) (*Verifier, error) {
	issuer = strings.TrimSpace(issuer)
	audience = strings.TrimSpace(audience)
	if issuer == "" {
		return nil, fmt.Errorf("issuer is required")
	}
	if audience == "" {
		return nil, fmt.Errorf("audience is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	instance, err := zitadelFromIssuer(issuer)
	if err != nil {
		return nil, err
	}

	authorizer, err := zauth.New[*oauth.IntrospectionContext](ctx, instance, oauth.WithJWT(audience, httpClient))
	if err != nil {
		return nil, fmt.Errorf("initialize zitadel authorizer: %w", err)
	}

	return &Verifier{authorizer: authorizer}, nil
}

func (v *Verifier) Verify(ctx context.Context, rawToken string) (auth.Claims, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return auth.Claims{}, fmt.Errorf("%w: token is empty", ErrTokenValidation)
	}

	authCtx, err := v.authorizer.CheckAuthorization(ctx, "Bearer "+rawToken)
	if err != nil {
		return auth.Claims{}, fmt.Errorf("%w: %v", ErrTokenValidation, err)
	}

	scope := authCtx.Scope.String()
	if scope == "" {
		scope = claimStringSlice(authCtx.Claims["scope"])
		if scope == "" {
			scope = claimStringSlice(authCtx.Claims["scp"])
		}
	}

	email := authCtx.Email
	if email == "" {
		email, _ = authCtx.Claims["email"].(string)
	}

	return auth.Claims{
		Subject:  authCtx.UserID(),
		Scope:    scope,
		Email:    email,
		RawToken: rawToken,
	}, nil
}

func zitadelFromIssuer(issuer string) (*zitadel.Zitadel, error) {
	parsed, err := url.Parse(issuer)
	if err != nil {
		return nil, fmt.Errorf("invalid issuer URL: %w", err)
	}

	if parsed.Scheme == "" && parsed.Host == "" {
		if strings.Contains(issuer, "/") {
			return nil, fmt.Errorf("issuer must be an absolute URL or bare host, got %q", issuer)
		}
		return zitadel.New(issuer), nil
	}

	if parsed.Hostname() == "" {
		return nil, fmt.Errorf("issuer URL must include host")
	}
	if parsed.Path != "" && parsed.Path != "/" {
		return nil, fmt.Errorf("issuer URL must not include path, got %q", parsed.Path)
	}

	domain := parsed.Hostname()
	port := parsed.Port()

	switch parsed.Scheme {
	case "https":
		if port == "" {
			return zitadel.New(domain), nil
		}
		portNum, err := strconv.ParseUint(port, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("invalid issuer port: %w", err)
		}
		return zitadel.New(domain, zitadel.WithPort(uint16(portNum))), nil
	case "http":
		if port == "" {
			port = "80"
		}
		return zitadel.New(domain, zitadel.WithInsecure(port)), nil
	default:
		return nil, fmt.Errorf("unsupported issuer scheme %q", parsed.Scheme)
	}
}

func claimStringSlice(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []string:
		return strings.Join(typed, " ")
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			itemString, ok := item.(string)
			if !ok || itemString == "" {
				continue
			}
			parts = append(parts, itemString)
		}
		return strings.Join(parts, " ")
	default:
		return ""
	}
}
