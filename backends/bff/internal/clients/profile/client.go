package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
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
	endpoint, err := url.JoinPath(c.baseURL, "me")
	if err != nil {
		return Me{}, fmt.Errorf("build endpoint: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Me{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+claims.RawToken)

	return c.doMeRequest(req)
}

func (c *HTTPClient) UpdateMe(ctx context.Context, claims auth.Claims, update UpdateMeRequest) (Me, error) {
	endpoint, err := url.JoinPath(c.baseURL, "me")
	if err != nil {
		return Me{}, fmt.Errorf("build endpoint: %w", err)
	}

	body, err := json.Marshal(update)
	if err != nil {
		return Me{}, fmt.Errorf("encode request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(body))
	if err != nil {
		return Me{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+claims.RawToken)
	req.Header.Set("Content-Type", "application/json")

	return c.doMeRequest(req)
}

func (c *HTTPClient) doMeRequest(req *http.Request) (Me, error) {
	resp, err := c.client.Do(req)
	if err != nil {
		return Me{}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Me{}, fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Me{}, &APIError{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(body))}
	}

	var me Me
	if err := json.Unmarshal(body, &me); err != nil {
		return Me{}, fmt.Errorf("decode response body: %w", err)
	}
	return me, nil
}
