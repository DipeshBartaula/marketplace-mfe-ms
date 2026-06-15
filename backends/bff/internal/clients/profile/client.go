package profile

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/transport/httpx"
)

type Me struct {
	ID          string `json:"id"`
	Email       string `json:"email,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	Nickname    string `json:"nickname,omitempty"`
	Gender      string `json:"gender,omitempty"`
	Language    string `json:"language,omitempty"`
}

type UpdateMeRequest struct {
	DisplayName *string `json:"displayName,omitempty"`
	FirstName   *string `json:"firstName,omitempty"`
	LastName    *string `json:"lastName,omitempty"`
	Nickname    *string `json:"nickname,omitempty"`
	Gender      *string `json:"gender,omitempty"`
	Language    *string `json:"language,omitempty"`
}

type Client interface {
	GetMe(ctx context.Context, claims auth.Claims) (Me, error)
	UpdateMe(ctx context.Context, claims auth.Claims, req UpdateMeRequest) (Me, error)
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("profile service returned status %d: %s", e.StatusCode, e.Message)
}

type TokenProvider interface {
	TokenForAudience(ctx context.Context, audience string, user auth.Claims) (string, error)
}

type HTTPClient struct {
	baseURL       string
	audience      string
	tokenProvider TokenProvider
	client        *http.Client
}

func NewHTTPClient(baseURL string, audience string, provider TokenProvider, client *http.Client) *HTTPClient {
	if client == nil {
		client = http.DefaultClient
	}
	return &HTTPClient{
		baseURL:       strings.TrimRight(baseURL, "/"),
		audience:      strings.TrimSpace(audience),
		tokenProvider: provider,
		client:        client,
	}
}

func (c *HTTPClient) GetMe(ctx context.Context, claims auth.Claims) (Me, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "me")
	if err != nil {
		return Me{}, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Me{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return Me{}, err
	}

	return c.doMeRequest(req)
}

func (c *HTTPClient) UpdateMe(ctx context.Context, claims auth.Claims, update UpdateMeRequest) (Me, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "me")
	if err != nil {
		return Me{}, err
	}

	req, err := httpx.NewJSONRequest(ctx, http.MethodPatch, endpoint, update)
	if err != nil {
		return Me{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return Me{}, err
	}

	return c.doMeRequest(req)
}

func (c *HTTPClient) addAuth(req *http.Request, claims auth.Claims) error {
	if c.tokenProvider == nil {
		return fmt.Errorf("profile token provider is not configured")
	}
	token, err := c.tokenProvider.TokenForAudience(req.Context(), c.audience, claims)
	if err != nil {
		return fmt.Errorf("resolve service token: %w", err)
	}
	httpx.SetBearerToken(req, token)
	return nil
}

func (c *HTTPClient) doMeRequest(req *http.Request) (Me, error) {
	return httpx.DoJSON[Me](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}
