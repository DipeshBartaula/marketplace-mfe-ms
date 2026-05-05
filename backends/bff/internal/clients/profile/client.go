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
}

type UpdateMeRequest struct {
	DisplayName *string `json:"displayName,omitempty"`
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

type HTTPClient struct {
	baseURL string
	client  *http.Client
}

func NewHTTPClient(baseURL string, client *http.Client) *HTTPClient {
	if client == nil {
		client = http.DefaultClient
	}
	return &HTTPClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  client,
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
	httpx.SetBearerToken(req, claims.RawToken)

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
	httpx.SetBearerToken(req, claims.RawToken)

	return c.doMeRequest(req)
}

func (c *HTTPClient) doMeRequest(req *http.Request) (Me, error) {
	return httpx.DoJSON[Me](c.client, req, func(statusCode int, message string) error {
		return &APIError{StatusCode: statusCode, Message: message}
	})
}
