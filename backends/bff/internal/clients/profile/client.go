package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/transport/httpx"
)

type Me struct {
	ID          string `json:"id"`
	Username    string `json:"username,omitempty"`
	Email       string `json:"email,omitempty"`
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	Nickname    string `json:"nickname,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Gender      string `json:"gender,omitempty"`
	Language    string `json:"language,omitempty"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

type UpdateMeRequest struct {
	Username    string `json:"username"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	Nickname    string `json:"nickname"`
	DisplayName string `json:"displayName"`
	Gender      string `json:"gender"`
	Language    string `json:"language"`
}

type AvatarResponse struct {
	ContentType string
	Body        io.ReadCloser
}

type Client interface {
	GetMe(ctx context.Context, claims auth.Claims) (Me, error)
	UpdateMe(ctx context.Context, claims auth.Claims, req UpdateMeRequest) (Me, error)
	GetAvatar(ctx context.Context, claims auth.Claims) (AvatarResponse, error)
	UploadAvatar(ctx context.Context, claims auth.Claims, filename string, content io.Reader) (Me, error)
}

type APIError struct {
	StatusCode int
	Code       string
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

func (c *HTTPClient) GetAvatar(ctx context.Context, claims auth.Claims) (AvatarResponse, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "me", "avatar")
	if err != nil {
		return AvatarResponse{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return AvatarResponse{}, err
	}
	if err := c.addAuth(req, claims); err != nil {
		return AvatarResponse{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return AvatarResponse{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return AvatarResponse{}, parseAPIError(resp)
	}

	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return AvatarResponse{ContentType: contentType, Body: resp.Body}, nil
}

func (c *HTTPClient) UploadAvatar(ctx context.Context, claims auth.Claims, filename string, content io.Reader) (Me, error) {
	endpoint, err := httpx.JoinPath(c.baseURL, "me", "avatar")
	if err != nil {
		return Me{}, err
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return Me{}, fmt.Errorf("create avatar form file: %w", err)
	}
	if _, err := io.Copy(part, content); err != nil {
		return Me{}, fmt.Errorf("write avatar form file: %w", err)
	}
	if err := writer.Close(); err != nil {
		return Me{}, fmt.Errorf("close avatar form writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, bytes.NewReader(body.Bytes()))
	if err != nil {
		return Me{}, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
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
		code, parsedMessage := parseServiceError(message)
		if parsedMessage == "" {
			parsedMessage = message
		}
		return &APIError{StatusCode: statusCode, Code: code, Message: parsedMessage}
	})
}

type serviceErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func parseServiceError(raw string) (code string, message string) {
	var body serviceErrorResponse
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		return "", raw
	}
	return body.Code, body.Message
}

func parseAPIError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	raw := strings.TrimSpace(string(body))
	code, message := parseServiceError(raw)
	if message == "" {
		message = raw
	}
	return &APIError{StatusCode: resp.StatusCode, Code: code, Message: message}
}
