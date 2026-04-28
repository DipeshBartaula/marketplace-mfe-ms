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
	"sync"
	"time"

	"user-service/internal/user/domain"
)

type Config struct {
	IssuerURL string

	HTTPTimeout time.Duration

	ServiceClientID string
	ServiceSecret   string
	ServiceScopes   []string

	ServiceTokenSkew  time.Duration
	DiscoveryCacheTTL time.Duration

	MaxResponseBodyLen int64
}

type Client struct {
	issuerURL string
	baseURL   string

	httpClient *http.Client
	maxBody    int64

	serviceClientID string
	serviceSecret   string
	serviceScopes   []string
	serviceSkew     time.Duration

	discoveryTTL time.Duration

	mu        sync.Mutex
	disc      discoveryDoc
	discAt    time.Time
	svcToken  string
	svcExpiry time.Time
}

func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	issuer := strings.TrimRight(strings.TrimSpace(cfg.IssuerURL), "/")
	if issuer == "" {
		return nil, errors.New("issuer url is empty")
	}

	timeout := cfg.HTTPTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	baseURL, err := issuerBaseURL(issuer)
	if err != nil {
		return nil, err
	}

	c := &Client{
		issuerURL: issuer,
		baseURL:   baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		maxBody:         cfg.MaxResponseBodyLen,
		serviceClientID: strings.TrimSpace(cfg.ServiceClientID),
		serviceSecret:   strings.TrimSpace(cfg.ServiceSecret),
		serviceScopes:   append([]string(nil), cfg.ServiceScopes...),
		serviceSkew:     cfg.ServiceTokenSkew,
		discoveryTTL:    cfg.DiscoveryCacheTTL,
		svcToken:        "",
		svcExpiry:       time.Time{},
		discAt:          time.Time{},
	}
	if c.maxBody <= 0 {
		c.maxBody = 32 << 10
	}
	if c.serviceSkew <= 0 {
		c.serviceSkew = 10 * time.Second
	}
	if c.discoveryTTL <= 0 {
		c.discoveryTTL = 10 * time.Minute
	}

	if err := c.refreshDiscovery(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func issuerBaseURL(issuer string) (string, error) {
	u, err := url.Parse(issuer)
	if err != nil {
		return "", err
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("invalid issuer url: %q", issuer)
	}
	u.Path = ""
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/"), nil
}

type discoveryDoc struct {
	Issuer           string `json:"issuer"`
	UserinfoEndpoint string `json:"userinfo_endpoint"`
	TokenEndpoint    string `json:"token_endpoint"`
}

func (c *Client) refreshDiscovery(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.issuerURL+"/.well-known/openid-configuration", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("oidc discovery failed: %s", resp.Status)
	}
	var d discoveryDoc
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return err
	}
	if strings.TrimRight(d.Issuer, "/") != c.issuerURL {
		return fmt.Errorf("issuer mismatch: discovery=%q config=%q", d.Issuer, c.issuerURL)
	}
	if d.UserinfoEndpoint == "" {
		d.UserinfoEndpoint = c.baseURL + "/oidc/v1/userinfo"
	}
	if d.TokenEndpoint == "" {
		d.TokenEndpoint = c.baseURL + "/oauth/v2/token"
	}
	c.mu.Lock()
	c.disc = d
	c.discAt = time.Now().UTC()
	c.mu.Unlock()
	return nil
}

func (c *Client) discovery(ctx context.Context) (discoveryDoc, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.discAt.IsZero() && time.Since(c.discAt) < c.discoveryTTL {
		return c.disc, nil
	}
	if err := c.refreshDiscovery(ctx); err != nil {
		return discoveryDoc{}, err
	}
	return c.disc, nil
}

func (c *Client) GetUserInfo(ctx context.Context, userAccessToken string) (domain.User, error) {
	disc, err := c.discovery(ctx)
	if err != nil {
		return domain.User{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, disc.UserinfoEndpoint, nil)
	if err != nil {
		return domain.User{}, err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(userAccessToken))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.User{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, c.maxBody))
		return domain.User{}, fmt.Errorf("userinfo failed: %s (%s)", resp.Status, strings.TrimSpace(string(b)))
	}
	var ui userinfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&ui); err != nil {
		return domain.User{}, err
	}
	return ui.ToDomain(), nil
}

func (c *Client) GetUserByID(ctx context.Context, userID string) (domain.User, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.User{}, errors.New("missing user id")
	}
	if c.serviceClientID == "" || c.serviceSecret == "" {
		return domain.User{}, errors.New("zitadel service credentials not configured")
	}

	token, err := c.serviceAccessToken(ctx)
	if err != nil {
		return domain.User{}, err
	}

	endpoint := c.baseURL + "/v2/users/" + url.PathEscape(userID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return domain.User{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.User{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, c.maxBody))
		return domain.User{}, fmt.Errorf("zitadel get user failed: %s (%s)", resp.Status, strings.TrimSpace(string(b)))
	}
	var ur userByIDResponse
	if err := json.NewDecoder(resp.Body).Decode(&ur); err != nil {
		return domain.User{}, err
	}
	return ur.ToDomain(), nil
}
