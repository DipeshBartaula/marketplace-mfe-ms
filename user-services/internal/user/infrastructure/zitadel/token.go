package zitadel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

func (c *Client) serviceAccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.svcToken != "" && time.Now().Before(c.svcExpiry.Add(-c.serviceSkew)) {
		tok := c.svcToken
		c.mu.Unlock()
		return tok, nil
	}
	c.mu.Unlock()

	disc, err := c.discovery(ctx)
	if err != nil {
		return "", err
	}
	if disc.TokenEndpoint == "" {
		return "", errors.New("missing token endpoint")
	}

	scope := strings.Join(c.serviceScopes, " ")
	form := url.Values{
		"grant_type": []string{"client_credentials"},
	}
	if strings.TrimSpace(scope) != "" {
		form.Set("scope", scope)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, disc.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.serviceClientID, c.serviceSecret)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, c.maxBody))
		return "", fmt.Errorf("client_credentials token failed: %s (%s)", resp.Status, strings.TrimSpace(string(b)))
	}
	var tr tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", err
	}
	if tr.AccessToken == "" {
		return "", errors.New("token endpoint returned empty access_token")
	}
	exp := time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)

	c.mu.Lock()
	c.svcToken = tr.AccessToken
	c.svcExpiry = exp
	c.mu.Unlock()

	return tr.AccessToken, nil
}
