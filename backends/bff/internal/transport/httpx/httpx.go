package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const maxResponseBodyBytes = 1 << 20

func JoinPath(baseURL string, path ...string) (string, error) {
	endpoint, err := url.JoinPath(strings.TrimRight(baseURL, "/"), path...)
	if err != nil {
		return "", fmt.Errorf("build endpoint: %w", err)
	}
	return endpoint, nil
}

func NewJSONRequest(ctx context.Context, method string, endpoint string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func SetBearerToken(req *http.Request, rawToken string) {
	req.Header.Set("Authorization", "Bearer "+rawToken)
}

func DoJSON[T any](client *http.Client, req *http.Request, statusErrFactory func(statusCode int, message string) error) (T, error) {
	var zero T

	resp, err := client.Do(req)
	if err != nil {
		return zero, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return zero, fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(string(body))
		if statusErrFactory != nil {
			return zero, statusErrFactory(resp.StatusCode, message)
		}
		return zero, fmt.Errorf("service returned status %d: %s", resp.StatusCode, message)
	}

	var decoded T
	if err := json.Unmarshal(body, &decoded); err != nil {
		return zero, fmt.Errorf("decode response body: %w", err)
	}

	return decoded, nil
}
