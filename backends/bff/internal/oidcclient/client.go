package oidcclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/transport/httpx"
)

type Client struct {
	issuerURL             string
	clientID              string
	clientSecret          string
	redirectURL           string
	postLogoutRedirectURL string
	scope                 string
	httpClient            *http.Client
}

type TokenSet struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
}

type Identity struct {
	Subject string
	Email   string
	Scope   string
}

type tokenResponse struct {
	TokenSet
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func New(issuerURL string, clientID string, clientSecret string, redirectURL string, postLogoutRedirectURL string, scope string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		issuerURL:             strings.TrimRight(issuerURL, "/"),
		clientID:              strings.TrimSpace(clientID),
		clientSecret:          strings.TrimSpace(clientSecret),
		redirectURL:           strings.TrimSpace(redirectURL),
		postLogoutRedirectURL: strings.TrimSpace(postLogoutRedirectURL),
		scope:                 strings.TrimSpace(scope),
		httpClient:            httpClient,
	}
}

func (c *Client) AuthorizationURL(state string) string {
	values := url.Values{}
	values.Set("response_type", "code")
	values.Set("client_id", c.clientID)
	values.Set("redirect_uri", c.redirectURL)
	values.Set("scope", c.scope)
	values.Set("state", state)
	return c.issuerURL + "/oauth/v2/authorize?" + values.Encode()
}

func (c *Client) RPLogoutURL(idTokenHint string) string {
	values := url.Values{}
	if strings.TrimSpace(idTokenHint) != "" {
		values.Set("id_token_hint", idTokenHint)
	}
	values.Set("post_logout_redirect_uri", c.postLogoutRedirectURL)
	return c.issuerURL + "/oidc/v1/end_session?" + values.Encode()
}

func (c *Client) ExchangeCode(ctx context.Context, code string) (TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", c.redirectURL)
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.clientSecret)
	return c.fetchToken(ctx, form)
}

func (c *Client) Refresh(ctx context.Context, refreshToken string) (TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.clientSecret)
	return c.fetchToken(ctx, form)
}

func (c *Client) TokenExchange(ctx context.Context, subjectToken string, audience string) (TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:token-exchange")
	form.Set("subject_token", subjectToken)
	form.Set("subject_token_type", "urn:ietf:params:oauth:token-type:access_token")
	form.Set("requested_token_type", "urn:ietf:params:oauth:token-type:access_token")
	form.Set("audience", audience)
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.clientSecret)
	return c.fetchToken(ctx, form)
}

func (c *Client) ParseIdentity(tokens TokenSet) (Identity, error) {
	claims, err := parseJWTClaims(tokens.IDToken)
	if err != nil {
		return Identity{}, err
	}
	subject, _ := claims["sub"].(string)
	email, _ := claims["email"].(string)
	scope := tokens.Scope
	if scope == "" {
		if claimScope, ok := claims["scope"].(string); ok {
			scope = claimScope
		}
	}
	if subject == "" {
		return Identity{}, fmt.Errorf("missing subject in id_token")
	}
	return Identity{Subject: subject, Email: email, Scope: scope}, nil
}

func (c *Client) fetchToken(ctx context.Context, form url.Values) (TokenSet, error) {
	tokenURL := c.issuerURL + "/oauth/v2/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return TokenSet{}, fmt.Errorf("build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := httpx.DoJSON[tokenResponse](c.httpClient, req, nil)
	if err != nil {
		return TokenSet{}, fmt.Errorf("token request failed: %w", err)
	}
	if response.AccessToken == "" {
		return TokenSet{}, fmt.Errorf("missing access token")
	}
	if response.Error != "" {
		return TokenSet{}, fmt.Errorf("oidc token error: %s (%s)", response.Error, response.ErrorDescription)
	}
	return response.TokenSet, nil
}

func parseJWTClaims(token string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid jwt format")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode jwt payload: %w", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("decode jwt claims: %w", err)
	}
	return claims, nil
}
