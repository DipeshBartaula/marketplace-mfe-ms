package zitadelassets

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

type Client struct {
	assetsBaseURL string
	httpClient    *http.Client
}

func New(issuerURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	base := strings.TrimRight(strings.TrimSpace(issuerURL), "/")
	return &Client{
		assetsBaseURL: base + "/assets/v1",
		httpClient:    httpClient,
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.assetsBaseURL != ""
}

func (c *Client) UploadMyAvatar(ctx context.Context, accessToken string, filename string, content io.Reader) error {
	if !c.Enabled() {
		return fmt.Errorf("zitadel assets service is not configured")
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return fmt.Errorf("access token is required")
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return fmt.Errorf("create avatar form file: %w", err)
	}
	if _, err := io.Copy(part, content); err != nil {
		return fmt.Errorf("write avatar form file: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("close avatar form writer: %w", err)
	}

	endpoint := c.assetsBaseURL + "/users/me/avatar"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body.Bytes()))
	if err != nil {
		return fmt.Errorf("build avatar upload request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("avatar upload request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return fmt.Errorf("avatar upload failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}

type AvatarResponse struct {
	ContentType string
	Body        io.ReadCloser
}

func (c *Client) GetMyAvatar(ctx context.Context, accessToken string) (AvatarResponse, error) {
	if !c.Enabled() {
		return AvatarResponse{}, fmt.Errorf("zitadel assets service is not configured")
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return AvatarResponse{}, fmt.Errorf("access token is required")
	}

	endpoint := c.assetsBaseURL + "/users/me/avatar"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return AvatarResponse{}, fmt.Errorf("build avatar fetch request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return AvatarResponse{}, fmt.Errorf("avatar fetch request failed: %w", err)
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return AvatarResponse{}, fmt.Errorf("avatar not found")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return AvatarResponse{}, fmt.Errorf("avatar fetch failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return AvatarResponse{ContentType: contentType, Body: resp.Body}, nil
}
