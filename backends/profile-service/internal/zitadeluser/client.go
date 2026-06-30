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

type UserProfile struct {
	ID          string
	Username    string
	Email       string
	FirstName   string
	LastName    string
	Nickname    string
	DisplayName string
	Gender      string
	Language    string
}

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
	httpClient *http.Client
}

func New(issuerURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		apiBaseURL: strings.TrimRight(strings.TrimSpace(issuerURL), "/"),
		httpClient: httpClient,
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.apiBaseURL != ""
}

func (c *Client) GetUser(ctx context.Context, accessToken string, userID string) (UserProfile, error) {
	if !c.Enabled() {
		return UserProfile{}, fmt.Errorf("zitadel user api is not configured")
	}
	accessToken = strings.TrimSpace(accessToken)
	userID = strings.TrimSpace(userID)
	if accessToken == "" {
		return UserProfile{}, fmt.Errorf("access token is required")
	}
	if userID == "" {
		return UserProfile{}, fmt.Errorf("user id is required")
	}

	body, status, err := c.doRequest(ctx, http.MethodGet, "/v2/users/"+userID, accessToken, nil)
	if err != nil {
		return UserProfile{}, err
	}
	if status < 200 || status >= 300 {
		return UserProfile{}, fmt.Errorf("get user failed: status %d: %s", status, strings.TrimSpace(string(body)))
	}

	var raw getUserResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return UserProfile{}, fmt.Errorf("decode get user response: %w", err)
	}
	return raw.toProfile(), nil
}

func (c *Client) UpdateUser(ctx context.Context, accessToken string, userID string, req UpdateProfileRequest) (UserProfile, error) {
	if !c.Enabled() {
		return UserProfile{}, fmt.Errorf("zitadel user api is not configured")
	}
	accessToken = strings.TrimSpace(accessToken)
	userID = strings.TrimSpace(userID)
	if accessToken == "" {
		return UserProfile{}, fmt.Errorf("access token is required")
	}
	if userID == "" {
		return UserProfile{}, fmt.Errorf("user id is required")
	}

	current, err := c.GetUser(ctx, accessToken, userID)
	if err != nil {
		return UserProfile{}, fmt.Errorf("load current user: %w", err)
	}

	merged := mergeProfile(current, req)
	payload := buildUpdatePayload(merged)
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return UserProfile{}, fmt.Errorf("encode update user request: %w", err)
	}

	body, status, err := c.doRequest(ctx, http.MethodPatch, "/v2/users/"+userID, accessToken, bodyBytes)
	if err != nil {
		return UserProfile{}, err
	}
	if status < 200 || status >= 300 {
		return UserProfile{}, fmt.Errorf("update user failed: status %d: %s", status, strings.TrimSpace(string(body)))
	}

	return merged, nil
}

func (c *Client) doRequest(ctx context.Context, method string, path string, accessToken string, body []byte) ([]byte, int, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	endpoint := c.apiBaseURL + path
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, 0, fmt.Errorf("build user api request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("user api request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read user api response: %w", err)
	}
	return respBody, resp.StatusCode, nil
}

type getUserResponse struct {
	User v2User `json:"user"`
}

type v2User struct {
	UserID             string  `json:"userId"`
	Username           string  `json:"username"`
	PreferredLoginName string  `json:"preferredLoginName"`
	Human              v2Human `json:"human"`
}

type v2Human struct {
	Profile v2Profile `json:"profile"`
	Email   v2Email   `json:"email"`
}

type v2Profile struct {
	GivenName         string `json:"givenName"`
	FamilyName        string `json:"familyName"`
	NickName          string `json:"nickName"`
	DisplayName       string `json:"displayName"`
	PreferredLanguage string `json:"preferredLanguage"`
	Gender            string `json:"gender"`
}

type v2Email struct {
	Email string `json:"email"`
}

func (r getUserResponse) toProfile() UserProfile {
	u := r.User
	return UserProfile{
		ID:          firstNonEmpty(u.UserID),
		Username:    firstNonEmpty(u.PreferredLoginName, u.Username),
		Email:       strings.TrimSpace(u.Human.Email.Email),
		FirstName:   strings.TrimSpace(u.Human.Profile.GivenName),
		LastName:    strings.TrimSpace(u.Human.Profile.FamilyName),
		Nickname:    strings.TrimSpace(u.Human.Profile.NickName),
		DisplayName: strings.TrimSpace(u.Human.Profile.DisplayName),
		Gender:      fromV2Gender(u.Human.Profile.Gender),
		Language:    strings.TrimSpace(u.Human.Profile.PreferredLanguage),
	}
}

func buildUpdatePayload(profile UserProfile) map[string]any {
	payload := map[string]any{}
	human := map[string]any{}
	profileFields := map[string]any{}

	if value := strings.TrimSpace(profile.FirstName); value != "" {
		profileFields["givenName"] = value
	}
	if value := strings.TrimSpace(profile.LastName); value != "" {
		profileFields["familyName"] = value
	}
	if value := strings.TrimSpace(profile.Nickname); value != "" {
		profileFields["nickName"] = value
	}
	if value := strings.TrimSpace(profile.DisplayName); value != "" {
		profileFields["displayName"] = value
	}
	if value := strings.TrimSpace(profile.Language); value != "" {
		profileFields["preferredLanguage"] = value
	}
	if gender := toV2Gender(profile.Gender); gender != "" {
		profileFields["gender"] = gender
	}
	if len(profileFields) > 0 {
		human["profile"] = profileFields
	}

	if username := strings.TrimSpace(profile.Username); username != "" {
		payload["username"] = username
	}

	if len(human) > 0 {
		payload["human"] = human
	} else if payload["username"] != nil {
		payload["human"] = map[string]any{}
	}

	return payload
}

func mergeProfile(current UserProfile, req UpdateProfileRequest) UserProfile {
	return UserProfile{
		ID:          current.ID,
		Username:    firstNonEmpty(strings.TrimSpace(req.Username), current.Username),
		Email:       current.Email,
		FirstName:   firstNonEmpty(strings.TrimSpace(req.FirstName), current.FirstName),
		LastName:    firstNonEmpty(strings.TrimSpace(req.LastName), current.LastName),
		Nickname:    firstNonEmpty(strings.TrimSpace(req.Nickname), current.Nickname),
		DisplayName: firstNonEmpty(strings.TrimSpace(req.DisplayName), current.DisplayName),
		Gender:      firstNonEmpty(strings.TrimSpace(req.Gender), current.Gender),
		Language:    firstNonEmpty(strings.TrimSpace(req.Language), current.Language),
	}
}

func toV2Gender(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "male", "gender_male", "2":
		return "GENDER_MALE"
	case "female", "gender_female", "1":
		return "GENDER_FEMALE"
	case "diverse", "gender_diverse", "other", "3":
		return "GENDER_DIVERSE"
	default:
		if strings.HasPrefix(strings.ToUpper(value), "GENDER_") {
			return strings.ToUpper(value)
		}
		return ""
	}
}

func fromV2Gender(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "GENDER_MALE":
		return "male"
	case "GENDER_FEMALE":
		return "female"
	case "GENDER_DIVERSE":
		return "diverse"
	default:
		return strings.TrimSpace(value)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
