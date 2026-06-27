package zitadeluser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type UpdateProfileRequest struct {
	Username    string
	FirstName   string
	LastName    string
	Nickname    string
	DisplayName string
	Gender      string
	Language    string
}

type Client struct {
	apiBaseURL string
	pat        string
	httpClient *http.Client
}

func New(apiBaseURL string, pat string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		apiBaseURL: strings.TrimRight(strings.TrimSpace(apiBaseURL), "/"),
		pat:        strings.TrimSpace(pat),
		httpClient: httpClient,
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.apiBaseURL != "" && c.pat != ""
}

func (c *Client) UpdateHumanUser(ctx context.Context, userID string, req UpdateProfileRequest) error {
	if !c.Enabled() {
		return fmt.Errorf("zitadel user service is not configured")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return fmt.Errorf("user id is required")
	}

	payload := buildUpdatePayload(req)
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode zitadel update request: %w", err)
	}

	endpoint := c.apiBaseURL + "/v2/users/" + userID
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build zitadel update request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.pat)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("zitadel update request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read zitadel update response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("zitadel update failed: status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}

func buildUpdatePayload(req UpdateProfileRequest) map[string]any {
	payload := map[string]any{}
	human := map[string]any{}

	profile := map[string]any{}
	if value := strings.TrimSpace(req.FirstName); value != "" {
		profile["givenName"] = value
	}
	if value := strings.TrimSpace(req.LastName); value != "" {
		profile["familyName"] = value
	}
	if value := strings.TrimSpace(req.Nickname); value != "" {
		profile["nickName"] = value
	}
	if value := strings.TrimSpace(req.DisplayName); value != "" {
		profile["displayName"] = value
	}
	if value := strings.TrimSpace(req.Language); value != "" {
		profile["preferredLanguage"] = value
	}
	if gender := toZitadelGender(req.Gender); gender != "" {
		profile["gender"] = gender
	}
	if len(profile) > 0 {
		human["profile"] = profile
	}

	if username := strings.TrimSpace(req.Username); username != "" {
		payload["username"] = username
	}

	if len(human) > 0 {
		payload["human"] = human
	} else if payload["username"] != nil {
		// ZITADEL requires the human branch when changing username on PATCH /v2/users/{id}.
		payload["human"] = map[string]any{}
	}

	if len(payload) == 0 {
		return map[string]any{}
	}
	return payload
}

func toZitadelGender(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "male", "gender_male", "2":
		return "GENDER_MALE"
	case "female", "gender_female", "1":
		return "GENDER_FEMALE"
	case "diverse", "gender_diverse", "other", "3":
		return "GENDER_DIVERSE"
	default:
		return ""
	}
}
