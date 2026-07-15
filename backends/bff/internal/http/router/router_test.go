package router

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	"example.com/microfrontends-and-microservices/backends/bff/internal/config"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
)

type fakeProfileClient struct {
	getMeResponse    profile.Me
	getMeErr         error
	updateMeResponse profile.Me
	updateMeErr      error
	lastClaims       auth.Claims
}

func (f *fakeProfileClient) GetMe(_ context.Context, claims auth.Claims) (profile.Me, error) {
	f.lastClaims = claims
	if f.getMeErr != nil {
		return profile.Me{}, f.getMeErr
	}
	return f.getMeResponse, nil
}

func (f *fakeProfileClient) UpdateMe(_ context.Context, claims auth.Claims, _ profile.UpdateMeRequest) (profile.Me, error) {
	f.lastClaims = claims
	if f.updateMeErr != nil {
		return profile.Me{}, f.updateMeErr
	}
	return f.updateMeResponse, nil
}

func (f *fakeProfileClient) GetAvatar(_ context.Context, claims auth.Claims) (profile.AvatarResponse, error) {
	f.lastClaims = claims
	return profile.AvatarResponse{}, errors.New("not implemented")
}

func (f *fakeProfileClient) UploadAvatar(_ context.Context, claims auth.Claims, _ string, _ io.Reader) (profile.Me, error) {
	f.lastClaims = claims
	return profile.Me{}, errors.New("not implemented")
}

func baseDeps(profileClient profile.Client, oidcServerURL string) Dependencies {
	cfg := config.Config{
		Version:                   "test",
		AllowedOrigins:            []string{"http://localhost:7000", "http://localhost:7001"},
		SessionCookieSecure:       false,
		SessionAbsoluteTTL:        24 * time.Hour,
		SessionIdleTTL:            30 * time.Minute,
		InternalJWTSecret:         "test-secret",
		DefaultReturnTo:           "/listings",
		OIDCIssuerURL:             oidcServerURL,
		OIDCClientID:              "client",
		OIDCClientSecret:          "secret",
		OIDCTokenAuthMethod:       "client_secret_post",
		OIDCRedirectURL:           "http://localhost:8080/auth/callback",
		OIDCPostLogoutRedirectURL: "http://localhost:7000/",
		OIDCScope:                 "openid profile email",
		OIDCStateSigningSecret:    "oidc-state-secret",
	}

	store := session.NewMemoryStore()
	sessionManager := session.NewManager(store, cfg.SessionIdleTTL, cfg.SessionAbsoluteTTL)
	oidc, err := oidcclient.New(
		cfg.OIDCIssuerURL,
		cfg.OIDCClientID,
		cfg.OIDCClientSecret,
		cfg.OIDCRedirectURL,
		cfg.OIDCPostLogoutRedirectURL,
		cfg.OIDCScope,
		cfg.OIDCTokenAuthMethod,
		cfg.OIDCPrivateKey,
		cfg.OIDCPrivateKeyID,
		cfg.OIDCStateSigningSecret,
		cfg.SessionCookieSecure,
		http.DefaultClient,
	)
	if err != nil {
		panic(err)
	}

	return Dependencies{
		Config:         cfg,
		SessionManager: sessionManager,
		ProfileClient:  profileClient,
		ListingClient:  &fakeListingClient{},
		OIDCClient:     oidc,
	}
}

type fakeListingClient struct {
	listing.Client
	addFavResponse    listing.Listing
	addFavErr         error
	getFavResponse    []listing.Listing
	getFavErr         error
	removeFavResponse listing.Listing
	removeFavErr      error
	lastClaims        auth.Claims
	lastListingID     string
}

func (f *fakeListingClient) AddFavorite(_ context.Context, claims auth.Claims, id string) (listing.Listing, error) {
	f.lastClaims = claims
	f.lastListingID = id
	if f.addFavErr != nil {
		return listing.Listing{}, f.addFavErr
	}
	return f.addFavResponse, nil
}

func (f *fakeListingClient) GetFavorites(_ context.Context, claims auth.Claims) ([]listing.Listing, error) {
	f.lastClaims = claims
	if f.getFavErr != nil {
		return nil, f.getFavErr
	}
	return f.getFavResponse, nil
}

func (f *fakeListingClient) RemoveFavorite(_ context.Context, claims auth.Claims, id string) (listing.Listing, error) {
	f.lastClaims = claims
	f.lastListingID = id
	if f.removeFavErr != nil {
		return listing.Listing{}, f.removeFavErr
	}
	return f.removeFavResponse, nil
}

func TestPublicEndpoints(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	router := NewRouter(baseDeps(&fakeProfileClient{}, oidcServer.URL))

	tests := []struct {
		name       string
		path       string
		expectCode int
	}{
		{name: "healthz", path: "/healthz", expectCode: http.StatusOK},
		{name: "readyz", path: "/readyz", expectCode: http.StatusOK},
		{name: "version", path: "/version", expectCode: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)
			if rec.Code != tc.expectCode {
				t.Fatalf("expected %d, got %d", tc.expectCode, rec.Code)
			}
		})
	}
}

func TestAuthLoginRedirectsToOIDC(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	router := NewRouter(baseDeps(&fakeProfileClient{}, oidcServer.URL))

	req := httptest.NewRequest(http.MethodGet, "/auth/login?returnTo=/account", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d", rec.Code)
	}
	location := rec.Header().Get("Location")
	if !strings.Contains(location, oidcServer.URL+"/oauth/v2/authorize") {
		t.Fatalf("expected oidc authorize redirect, got %s", location)
	}
	if !strings.Contains(location, "state=") {
		t.Fatalf("expected state query in redirect, got %s", location)
	}
}

func TestAuthCallbackSetsCookiesAndRedirects(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	router := NewRouter(baseDeps(&fakeProfileClient{}, oidcServer.URL))

	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login?returnTo=/account", nil)
	loginRec := httptest.NewRecorder()
	router.ServeHTTP(loginRec, loginReq)
	location := loginRec.Header().Get("Location")
	u, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse location: %v", err)
	}
	state := u.Query().Get("state")
	if state == "" {
		t.Fatal("expected state")
	}

	callbackReq := httptest.NewRequest(http.MethodGet, "/auth/callback?code=test-code&state="+url.QueryEscape(state), nil)
	for _, cookie := range loginRec.Result().Cookies() {
		callbackReq.AddCookie(cookie)
	}
	callbackRec := httptest.NewRecorder()
	router.ServeHTTP(callbackRec, callbackReq)

	if callbackRec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d body=%s", callbackRec.Code, callbackRec.Body.String())
	}
	if callbackRec.Header().Get("Location") != "/account" {
		t.Fatalf("expected redirect /account, got %s", callbackRec.Header().Get("Location"))
	}
	cookies := callbackRec.Header().Values("Set-Cookie")
	if len(cookies) < 2 {
		t.Fatalf("expected session and csrf cookies, got %v", cookies)
	}
	if !containsCookie(cookies, "__Host-sid=") {
		t.Fatalf("missing session cookie: %v", cookies)
	}
	if !containsCookie(cookies, "csrf=") {
		t.Fatalf("missing csrf cookie: %v", cookies)
	}
}

func TestAuthCallbackStoresUserInfoClaims(t *testing.T) {
	oidcServer := newFakeOIDCServerWithUserInfo(t, true, false)
	defer oidcServer.Close()

	fakeClient := &fakeProfileClient{getMeResponse: profile.Me{ID: "user-123"}}
	deps := baseDeps(fakeClient, oidcServer.URL)
	router := NewRouter(deps)

	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login?returnTo=/account", nil)
	loginRec := httptest.NewRecorder()
	router.ServeHTTP(loginRec, loginReq)
	location := loginRec.Header().Get("Location")
	u, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse location: %v", err)
	}
	state := u.Query().Get("state")
	if state == "" {
		t.Fatal("expected state")
	}

	callbackReq := httptest.NewRequest(http.MethodGet, "/auth/callback?code=test-code&state="+url.QueryEscape(state), nil)
	for _, cookie := range loginRec.Result().Cookies() {
		callbackReq.AddCookie(cookie)
	}
	callbackRec := httptest.NewRecorder()
	router.ServeHTTP(callbackRec, callbackReq)
	if callbackRec.Code != http.StatusFound {
		t.Fatalf("expected callback 302, got %d", callbackRec.Code)
	}

	sid := readCookieValue(callbackRec.Result().Cookies(), "__Host-sid")
	if sid == "" {
		t.Fatal("expected session cookie")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sid})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["email"] != "userinfo@example.com" {
		t.Fatalf("expected userinfo email, got %v", resp["email"])
	}
	if resp["displayName"] != "User Info Name" {
		t.Fatalf("expected userinfo displayName, got %v", resp["displayName"])
	}
}

func TestAuthCallbackFallsBackWhenUserInfoFails(t *testing.T) {
	oidcServer := newFakeOIDCServerWithUserInfo(t, false, true)
	defer oidcServer.Close()

	fakeClient := &fakeProfileClient{getMeResponse: profile.Me{ID: "user-123"}}
	deps := baseDeps(fakeClient, oidcServer.URL)
	router := NewRouter(deps)

	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login?returnTo=/account", nil)
	loginRec := httptest.NewRecorder()
	router.ServeHTTP(loginRec, loginReq)
	location := loginRec.Header().Get("Location")
	u, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse location: %v", err)
	}
	state := u.Query().Get("state")
	if state == "" {
		t.Fatal("expected state")
	}

	callbackReq := httptest.NewRequest(http.MethodGet, "/auth/callback?code=test-code&state="+url.QueryEscape(state), nil)
	for _, cookie := range loginRec.Result().Cookies() {
		callbackReq.AddCookie(cookie)
	}
	callbackRec := httptest.NewRecorder()
	router.ServeHTTP(callbackRec, callbackReq)
	if callbackRec.Code != http.StatusFound {
		t.Fatalf("expected callback 302, got %d", callbackRec.Code)
	}

	sid := readCookieValue(callbackRec.Result().Cookies(), "__Host-sid")
	if sid == "" {
		t.Fatal("expected session cookie")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sid})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["email"] != "idtoken@example.com" {
		t.Fatalf("expected id_token fallback email, got %v", resp["email"])
	}
	if resp["displayName"] != "Id Token Name" {
		t.Fatalf("expected id_token fallback displayName, got %v", resp["displayName"])
	}
}

func TestProtectedEndpointRequiresSession(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	router := NewRouter(baseDeps(&fakeProfileClient{}, oidcServer.URL))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestGetMeWithValidSession(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	fakeClient := &fakeProfileClient{getMeResponse: profile.Me{
		ID:          "user-123",
		Email:       "user@example.com",
		DisplayName: "Sahaj",
		FirstName:   "Sahaj",
		LastName:    "Antony",
		Nickname:    "sahaj",
	}}
	deps := baseDeps(fakeClient, oidcServer.URL)
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%s", rec.Code, rec.Body.String())
	}
	if fakeClient.lastClaims.Subject != "user-123" {
		t.Fatalf("expected claims subject user-123, got %s", fakeClient.lastClaims.Subject)
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["isAuthenticated"] != true {
		t.Fatalf("expected isAuthenticated=true, got %v", resp["isAuthenticated"])
	}
	if resp["firstName"] != "Sahaj" {
		t.Fatalf("expected firstName from zitadel userinfo, got %v", resp["firstName"])
	}
	if resp["lastName"] != "Antony" {
		t.Fatalf("expected lastName from zitadel userinfo, got %v", resp["lastName"])
	}
	if resp["nickname"] != "sahaj" {
		t.Fatalf("expected nickname from zitadel userinfo, got %v", resp["nickname"])
	}
}

func TestPatchRequiresCSRF(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	deps := baseDeps(&fakeProfileClient{}, oidcServer.URL)
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/account/me", bytes.NewBufferString(`{"firstName":"Akhil","lastName":"Sajan","displayName":"Akhil Sajan","username":"user@example.com","gender":"male","language":"en","nickname":"akhxl"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	req.AddCookie(&http.Cookie{Name: "csrf", Value: "wrong"})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestPatchWithCSRF(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	fakeClient := &fakeProfileClient{updateMeResponse: profile.Me{ID: "user-123", DisplayName: "A"}}
	deps := baseDeps(fakeClient, oidcServer.URL)
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/account/me", bytes.NewBufferString(`{"firstName":"Akhil","lastName":"Sajan","displayName":"Akhil Sajan","username":"user@example.com","gender":"male","language":"en","nickname":"akhxl"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", sess.CSRFToken)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	req.AddCookie(&http.Cookie{Name: "csrf", Value: sess.CSRFToken})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestLogoutClearsCookies(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	deps := baseDeps(&fakeProfileClient{}, oidcServer.URL)
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.Header.Set("X-CSRF-Token", sess.CSRFToken)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	req.AddCookie(&http.Cookie{Name: "csrf", Value: sess.CSRFToken})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	cookies := rec.Header().Values("Set-Cookie")
	if !containsCookie(cookies, "__Host-sid=") || !containsCookie(cookies, "Max-Age=0") {
		t.Fatalf("expected cleared session cookie, got %v", cookies)
	}
}

func TestCORSAllowlistedOrigin(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	router := NewRouter(baseDeps(&fakeProfileClient{}, oidcServer.URL))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/account/me", nil)
	req.Header.Set("Origin", "http://localhost:7000")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:7000" {
		t.Fatalf("expected allow origin header")
	}
}

func TestProfileClientErrorIsMappedToJSONError(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	fakeClient := &fakeProfileClient{getMeErr: &profile.APIError{StatusCode: http.StatusServiceUnavailable, Message: "down"}}
	deps := baseDeps(fakeClient, oidcServer.URL)
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("expected valid json error response: %v", err)
	}
	if resp["code"] == "" || resp["message"] == "" || resp["requestId"] == "" {
		t.Fatalf("expected code/message/requestId in error response: %v", resp)
	}
}

func createTestSession(t *testing.T, manager *session.Manager) session.Record {
	t.Helper()
	record, err := manager.Create(context.Background(), "user-123", "user@example.com", "Sahaj", "openid profile", "access-token", "refresh-token", "id-token")
	if err != nil {
		t.Fatalf("create test session: %v", err)
	}
	return record
}

func containsCookie(cookies []string, needle string) bool {
	for _, cookie := range cookies {
		if strings.Contains(cookie, needle) {
			return true
		}
	}
	return false
}

func readCookieValue(cookies []*http.Cookie, name string) string {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

func newFakeOIDCServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/v2/token":
			if err := r.ParseForm(); err != nil {
				t.Fatalf("parse form: %v", err)
			}
			grantType := r.Form.Get("grant_type")
			if grantType != "authorization_code" && grantType != "urn:ietf:params:oauth:grant-type:token-exchange" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": "unsupported_grant_type"})
				return
			}
			if grantType == "authorization_code" && r.Form.Get("code") == "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
				return
			}
			idToken := makeTestJWT(t, map[string]any{
				"sub":   "user-123",
				"email": "user@example.com",
				"scope": "openid profile email",
			})
			accessToken := "access-token"
			if grantType == "urn:ietf:params:oauth:grant-type:token-exchange" {
				accessToken = "service-access-token"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  accessToken,
				"refresh_token": "refresh-token",
				"id_token":      idToken,
				"token_type":    "Bearer",
				"expires_in":    3600,
				"scope":         "openid profile email",
			})
		case "/oidc/v1/userinfo":
			if got := r.Header.Get("Authorization"); got != "Bearer access-token" {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]any{"code": "unauthorized", "message": "missing bearer"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub":                "user-123",
				"email":              "user@example.com",
				"name":               "Sahaj Profile",
				"given_name":         "Sahaj",
				"family_name":        "Antony",
				"nickname":           "sahaj",
				"gender":             "male",
				"locale":             "en",
				"preferred_username": "sahaj@example.com",
			})
		default:
			if r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v2/users/") {
				if got := r.Header.Get("Authorization"); got != "Bearer test-pat" {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(map[string]any{})
				return
			}
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func newFakeOIDCServerWithUserInfo(t *testing.T, userInfoSuccess bool, includeIDTokenProfile bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/v2/token":
			if err := r.ParseForm(); err != nil {
				t.Fatalf("parse form: %v", err)
			}
			grantType := r.Form.Get("grant_type")
			if grantType != "authorization_code" && grantType != "urn:ietf:params:oauth:grant-type:token-exchange" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": "unsupported_grant_type"})
				return
			}
			idTokenClaims := map[string]any{
				"sub":   "user-123",
				"scope": "openid profile email",
			}
			if includeIDTokenProfile {
				idTokenClaims["email"] = "idtoken@example.com"
				idTokenClaims["name"] = "Id Token Name"
			}
			idToken := makeTestJWT(t, idTokenClaims)
			accessToken := "access-token"
			if grantType == "urn:ietf:params:oauth:grant-type:token-exchange" {
				accessToken = "service-access-token"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  accessToken,
				"refresh_token": "refresh-token",
				"id_token":      idToken,
				"token_type":    "Bearer",
				"expires_in":    3600,
				"scope":         "openid profile email",
			})
		case "/oidc/v1/userinfo":
			if got := r.Header.Get("Authorization"); got != "Bearer access-token" {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]any{"code": "unauthorized", "message": "missing bearer"})
				return
			}
			if !userInfoSuccess {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]any{"code": "boom", "message": "userinfo failed"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub":                "user-123",
				"email":              "userinfo@example.com",
				"name":               "User Info Name",
				"preferred_username": "userinfo.username",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func makeTestJWT(t *testing.T, claims map[string]any) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	return fmt.Sprintf("%s.%s.", header, payload)
}

func TestCORSRejectsNonAllowlistedOrigin(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	router := NewRouter(baseDeps(&fakeProfileClient{}, oidcServer.URL))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/account/me", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("expected empty allow origin, got %s", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestInvalidStateRejected(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	router := NewRouter(baseDeps(&fakeProfileClient{}, oidcServer.URL))
	req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=test-code&state=invalid", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestProfileClientUnhandledErrorMappedTo500(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	fakeClient := &fakeProfileClient{getMeErr: errors.New("boom")}
	deps := baseDeps(fakeClient, oidcServer.URL)
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestGetFavoritesSuccess(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	fakeListings := []listing.Listing{
		{ID: "listing-123", Title: "Test Item", Price: 42.0},
	}
	fakeListingCl := &fakeListingClient{getFavResponse: fakeListings}
	
	deps := baseDeps(&fakeProfileClient{}, oidcServer.URL)
	deps.ListingClient = fakeListingCl
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/favorites/", nil)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	
	var resp []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp) != 1 || resp[0]["id"] != "listing-123" {
		t.Fatalf("expected 1 listing with id listing-123, got %v", resp)
	}
}

func TestAddFavoriteSuccess(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	fakeListingCl := &fakeListingClient{
		addFavResponse: listing.Listing{ID: "listing-123", Title: "Test Item"},
	}
	
	deps := baseDeps(&fakeProfileClient{}, oidcServer.URL)
	deps.ListingClient = fakeListingCl
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/favorites/listing-123", nil)
	req.Header.Set("X-CSRF-Token", sess.CSRFToken)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	req.AddCookie(&http.Cookie{Name: "csrf", Value: sess.CSRFToken})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", rec.Code, rec.Body.String())
	}
	if fakeListingCl.lastListingID != "listing-123" {
		t.Fatalf("expected listing ID listing-123, got %s", fakeListingCl.lastListingID)
	}
}

func TestRemoveFavoriteSuccess(t *testing.T) {
	oidcServer := newFakeOIDCServer(t)
	defer oidcServer.Close()

	fakeListingCl := &fakeListingClient{
		removeFavResponse: listing.Listing{ID: "listing-123", Title: "Test Item"},
	}
	
	deps := baseDeps(&fakeProfileClient{}, oidcServer.URL)
	deps.ListingClient = fakeListingCl
	router := NewRouter(deps)
	sess := createTestSession(t, deps.SessionManager)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/favorites/listing-123", nil)
	req.Header.Set("X-CSRF-Token", sess.CSRFToken)
	req.AddCookie(&http.Cookie{Name: "__Host-sid", Value: sess.ID})
	req.AddCookie(&http.Cookie{Name: "csrf", Value: sess.CSRFToken})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if fakeListingCl.lastListingID != "listing-123" {
		t.Fatalf("expected listing ID listing-123, got %s", fakeListingCl.lastListingID)
	}
}
