package oidc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type UserInfo struct {
	Subject           string
	Email             string
	Name              string
	GivenName         string
	FamilyName        string
	Nickname          string
	Gender            string
	Locale            string
	PreferredUsername string
}

type UserInfoClient struct {
	issuerURL  string
	httpClient *http.Client
}

func NewUserInfoClient(issuerURL string, httpClient *http.Client) *UserInfoClient {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &UserInfoClient{
		issuerURL:  strings.TrimRight(strings.TrimSpace(issuerURL), "/"),
		httpClient: httpClient,
	}
}

func (c *UserInfoClient) Enabled() bool {
	return c != nil && c.issuerURL != ""
}

func (c *UserInfoClient) FetchUserInfo(ctx context.Context, accessToken string) (UserInfo, error) {
	token := strings.TrimSpace(accessToken)
	if token == "" {
		return UserInfo{}, fmt.Errorf("access token is required")
	}
	if !c.Enabled() {
		return UserInfo{}, fmt.Errorf("oidc issuer is not configured")
	}

	userInfoURL := c.issuerURL + "/oidc/v1/userinfo"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, userInfoURL, nil)
	if err != nil {
		return UserInfo{}, fmt.Errorf("build userinfo request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return UserInfo{}, fmt.Errorf("userinfo request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return UserInfo{}, fmt.Errorf("read userinfo response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return UserInfo{}, fmt.Errorf("userinfo request failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return UserInfo{}, fmt.Errorf("decode userinfo response: %w", err)
	}
	return parseUserInfoClaims(raw)
}

func parseUserInfoClaims(raw map[string]any) (UserInfo, error) {
	subject := claimString(raw, "sub")
	if subject == "" {
		return UserInfo{}, fmt.Errorf("userinfo response missing sub")
	}

	return UserInfo{
		Subject:           subject,
		Email:             claimString(raw, "email"),
		Name:              claimString(raw, "name"),
		GivenName:         claimString(raw, "given_name"),
		FamilyName:        claimString(raw, "family_name"),
		Nickname:          claimString(raw, "nickname"),
		Gender:            normalizeGender(raw["gender"]),
		Locale:            normalizeLocale(raw["locale"]),
		PreferredUsername: claimString(raw, "preferred_username"),
	}, nil
}

func claimString(raw map[string]any, key string) string {
	value, ok := raw[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case fmt.Stringer:
		return strings.TrimSpace(typed.String())
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func normalizeGender(value any) string {
	if value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "male", "gender_male", "2":
			return "male"
		case "female", "gender_female", "1":
			return "female"
		case "diverse", "gender_diverse", "3", "other":
			return "diverse"
		default:
			return strings.TrimSpace(typed)
		}
	case float64:
		switch int(typed) {
		case 1:
			return "female"
		case 2:
			return "male"
		case 3:
			return "diverse"
		}
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func normalizeLocale(value any) string {
	if value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case map[string]any:
		if tag := claimString(typed, "tag"); tag != "" {
			return tag
		}
		if language := claimString(typed, "language"); language != "" {
			return language
		}
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
