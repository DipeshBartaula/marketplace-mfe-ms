package oidcclient

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/transport/httpx"
	"github.com/go-jose/go-jose/v4"
	zitadelclient "github.com/zitadel/oidc/v3/pkg/client"
	"github.com/zitadel/oidc/v3/pkg/client/rp"
	httphelper "github.com/zitadel/oidc/v3/pkg/http"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"golang.org/x/oauth2"
)

const (
	stateCookieName              = "state"
	pkceCookieName               = "pkce"
	TokenAuthMethodSecretPost    = "client_secret_post"
	TokenAuthMethodPrivateKeyJWT = "private_key_jwt"
)

type Client struct {
	issuerURL             string
	clientID              string
	clientSecret          string
	redirectURL           string
	postLogoutRedirectURL string
	scope                 string
	tokenAuthMethod       string
	httpClient            *http.Client
	cookieHandler         *httphelper.CookieHandler
	relyingParty          rp.RelyingParty
	privateJWTSigner      jose.Signer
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
	Subject     string
	Email       string
	DisplayName string
	FirstName   string
	LastName    string
	Nickname    string
	Gender      string
	Language    string
	Scope       string
}

type UserInfo struct {
	Subject           string `json:"sub"`
	Email             string `json:"email,omitempty"`
	Name              string `json:"name,omitempty"`
	PreferredUsername string `json:"preferred_username,omitempty"`
	GivenName         string `json:"given_name,omitempty"`
	FamilyName        string `json:"family_name,omitempty"`
	Nickname          string `json:"nickname,omitempty"`
	Gender            string `json:"gender,omitempty"`
	Locale            string `json:"locale,omitempty"`
}

type UpdateProfileRequest struct {
	FirstName         string `json:"firstName"`
	LastName          string `json:"lastName"`
	DisplayName       string `json:"displayName"`
	NickName          string `json:"nickName,omitempty"`
	PreferredLanguage string `json:"preferredLanguage,omitempty"`
	Gender            string `json:"gender,omitempty"`
}


type tokenResponse struct {
	TokenSet
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func New(
	issuerURL string,
	clientID string,
	clientSecret string,
	redirectURL string,
	postLogoutRedirectURL string,
	scope string,
	tokenAuthMethod string,
	privateKeyPEM string,
	privateKeyID string,
	stateSecret string,
	cookieSecure bool,
	httpClient *http.Client,
) (*Client, error) {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	method := strings.TrimSpace(tokenAuthMethod)
	if method == "" {
		method = TokenAuthMethodSecretPost
	}
	if method != TokenAuthMethodSecretPost && method != TokenAuthMethodPrivateKeyJWT {
		return nil, fmt.Errorf("unsupported oidc token auth method: %s", method)
	}
	var signer jose.Signer
	if method == TokenAuthMethodPrivateKeyJWT {
		privateKeyPEM = normalizePrivateKey(privateKeyPEM)
		if strings.TrimSpace(privateKeyPEM) == "" || strings.TrimSpace(privateKeyID) == "" {
			return nil, fmt.Errorf("private_key_jwt requires key and key id")
		}
		var err error
		signer, err = zitadelclient.NewSignerFromPrivateKeyByte([]byte(privateKeyPEM), strings.TrimSpace(privateKeyID))
		if err != nil {
			return nil, fmt.Errorf("create private_key_jwt signer: %w", err)
		}
	}

	hashKey, blockKey := deriveCookieKeys(stateSecret)
	cookieOpts := make([]httphelper.CookieHandlerOpt, 0, 1)
	if !cookieSecure {
		cookieOpts = append(cookieOpts, httphelper.WithUnsecure())
	}
	cookieHandler := httphelper.NewCookieHandler(hashKey, blockKey, cookieOpts...)
	oauthConfig := &oauth2.Config{
		ClientID:     strings.TrimSpace(clientID),
		ClientSecret: strings.TrimSpace(clientSecret),
		RedirectURL:  strings.TrimSpace(redirectURL),
		Scopes:       strings.Fields(strings.TrimSpace(scope)),
		Endpoint: oauth2.Endpoint{
			AuthURL:  strings.TrimRight(issuerURL, "/") + "/oauth/v2/authorize",
			TokenURL: strings.TrimRight(issuerURL, "/") + "/oauth/v2/token",
		},
	}
	relyingParty, err := rp.NewRelyingPartyOAuth(
		oauthConfig,
		rp.WithPKCE(cookieHandler),
		rp.WithHTTPClient(httpClient),
	)
	if err != nil {
		return nil, fmt.Errorf("configure oidc relying party: %w", err)
	}

	return &Client{
		issuerURL:             strings.TrimRight(issuerURL, "/"),
		clientID:              strings.TrimSpace(clientID),
		clientSecret:          strings.TrimSpace(clientSecret),
		redirectURL:           strings.TrimSpace(redirectURL),
		postLogoutRedirectURL: strings.TrimSpace(postLogoutRedirectURL),
		scope:                 strings.TrimSpace(scope),
		tokenAuthMethod:       method,
		httpClient:            httpClient,
		cookieHandler:         cookieHandler,
		relyingParty:          relyingParty,
		privateJWTSigner:      signer,
	}, nil
}

func (c *Client) BeginAuthorization(w http.ResponseWriter, r *http.Request, state string) error {
	if strings.TrimSpace(state) == "" {
		return fmt.Errorf("state must not be empty")
	}
	rp.AuthURLHandler(func() string { return state }, c.relyingParty)(w, r)
	return nil
}

func (c *Client) ReadState(w http.ResponseWriter, r *http.Request) (string, error) {
	state, err := c.cookieHandler.CheckQueryCookie(r, stateCookieName)
	if err != nil {
		return "", err
	}
	c.cookieHandler.DeleteCookie(w, stateCookieName)
	return state, nil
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
	return c.exchangeCode(ctx, code, "")
}

func (c *Client) ExchangeCodeWithPKCE(ctx context.Context, w http.ResponseWriter, r *http.Request, code string) (TokenSet, error) {
	verifier, err := c.cookieHandler.CheckCookie(r, pkceCookieName)
	if err != nil {
		return TokenSet{}, fmt.Errorf("read pkce verifier: %w", err)
	}
	c.cookieHandler.DeleteCookie(w, pkceCookieName)
	return c.exchangeCode(ctx, code, verifier)
}

func (c *Client) exchangeCode(ctx context.Context, code string, codeVerifier string) (TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", c.redirectURL)
	if err := c.applyClientAuth(form); err != nil {
		return TokenSet{}, err
	}
	if strings.TrimSpace(codeVerifier) != "" {
		form.Set("code_verifier", codeVerifier)
	}
	return c.fetchToken(ctx, form)
}

func (c *Client) Refresh(ctx context.Context, refreshToken string) (TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	if err := c.applyClientAuth(form); err != nil {
		return TokenSet{}, err
	}
	return c.fetchToken(ctx, form)
}

func (c *Client) TokenExchange(ctx context.Context, subjectToken string, audience string) (TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:token-exchange")
	form.Set("subject_token", subjectToken)
	form.Set("subject_token_type", "urn:ietf:params:oauth:token-type:access_token")
	form.Set("requested_token_type", "urn:ietf:params:oauth:token-type:access_token")
	form.Set("audience", audience)
	if err := c.applyClientAuth(form); err != nil {
		return TokenSet{}, err
	}
	return c.fetchToken(ctx, form)
}

func (c *Client) ParseIdentity(tokens TokenSet) (Identity, error) {
	claims, err := parseJWTClaims(tokens.IDToken)
	if err != nil {
		return Identity{}, err
	}
	subject, _ := claims["sub"].(string)
	email, _ := claims["email"].(string)
	displayName, _ := claims["name"].(string)
	if strings.TrimSpace(displayName) == "" {
		displayName, _ = claims["preferred_username"].(string)
	}
	firstName, _ := claims["given_name"].(string)
	lastName, _ := claims["family_name"].(string)
	nickname, _ := claims["nickname"].(string)
	gender, _ := claims["gender"].(string)
	language, _ := claims["locale"].(string)
	
	scope := tokens.Scope
	if scope == "" {
		if claimScope, ok := claims["scope"].(string); ok {
			scope = claimScope
		}
	}
	if subject == "" {
		return Identity{}, fmt.Errorf("missing subject in id_token")
	}
	return Identity{
		Subject:     subject,
		Email:       strings.TrimSpace(email),
		DisplayName: strings.TrimSpace(displayName),
		FirstName:   strings.TrimSpace(firstName),
		LastName:    strings.TrimSpace(lastName),
		Nickname:    strings.TrimSpace(nickname),
		Gender:      strings.TrimSpace(gender),
		Language:    strings.TrimSpace(language),
		Scope:       scope,
	}, nil
}

func (c *Client) FetchUserInfo(ctx context.Context, accessToken string) (UserInfo, error) {
	token := strings.TrimSpace(accessToken)
	if token == "" {
		return UserInfo{}, fmt.Errorf("access token is required")
	}
	userInfoURL := c.issuerURL + "/oidc/v1/userinfo"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, userInfoURL, nil)
	if err != nil {
		return UserInfo{}, fmt.Errorf("build userinfo request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	info, err := httpx.DoJSON[UserInfo](c.httpClient, req, nil)
	if err != nil {
		return UserInfo{}, fmt.Errorf("userinfo request failed: %w", err)
	}
	if strings.TrimSpace(info.Subject) == "" {
		return UserInfo{}, fmt.Errorf("userinfo response missing sub")
	}
	info.Subject = strings.TrimSpace(info.Subject)
	info.Email = strings.TrimSpace(info.Email)
	info.Name = strings.TrimSpace(info.Name)
	info.PreferredUsername = strings.TrimSpace(info.PreferredUsername)
	info.GivenName = strings.TrimSpace(info.GivenName)
	info.FamilyName = strings.TrimSpace(info.FamilyName)
	info.Nickname = strings.TrimSpace(info.Nickname)
	info.Gender = strings.TrimSpace(info.Gender)
	info.Locale = strings.TrimSpace(info.Locale)
	return info, nil
}

func (c *Client) UpdateProfile(ctx context.Context, accessToken string, update UpdateProfileRequest) error {
	token := strings.TrimSpace(accessToken)
	if token == "" {
		return fmt.Errorf("access token is required")
	}
	profileURL := c.issuerURL + "/auth/v1/users/me/profile"

	bodyBytes, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("marshal profile update: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, profileURL, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return fmt.Errorf("build profile update request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("profile update request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("profile update returned status %d: %s", resp.StatusCode, errResp.Message)
	}

	return nil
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

func deriveCookieKeys(secret string) ([]byte, []byte) {
	hashKey := sha256.Sum256([]byte("oidc-state-hash:" + strings.TrimSpace(secret)))
	blockKey := sha256.Sum256([]byte("oidc-state-block:" + strings.TrimSpace(secret)))
	return hashKey[:], blockKey[:]
}

func (c *Client) applyClientAuth(form url.Values) error {
	form.Set("client_id", c.clientID)

	switch c.tokenAuthMethod {
	case TokenAuthMethodSecretPost:
		if strings.TrimSpace(c.clientSecret) == "" {
			return fmt.Errorf("missing client secret for client_secret_post")
		}
		form.Set("client_secret", c.clientSecret)
		return nil
	case TokenAuthMethodPrivateKeyJWT:
		if c.privateJWTSigner == nil {
			return fmt.Errorf("missing signer for private_key_jwt")
		}
		assertion, err := zitadelclient.SignedJWTProfileAssertion(
			c.clientID,
			[]string{c.issuerURL, c.issuerURL + "/oauth/v2/token"},
			time.Hour,
			c.privateJWTSigner,
		)
		if err != nil {
			return fmt.Errorf("create client assertion: %w", err)
		}
		form.Set("client_assertion", assertion)
		form.Set("client_assertion_type", oidc.ClientAssertionTypeJWTAssertion)
		return nil
	default:
		return fmt.Errorf("unsupported token auth method: %s", c.tokenAuthMethod)
	}
}

func normalizePrivateKey(raw string) string {
	return strings.TrimSpace(strings.ReplaceAll(raw, "\\n", "\n"))
}
