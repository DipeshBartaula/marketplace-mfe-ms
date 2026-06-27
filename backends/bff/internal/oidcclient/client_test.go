package oidcclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestBeginAuthorizationSetsRedirectAndCookies(t *testing.T) {
	client := mustNewSecretPostClient(t, "https://issuer.example.com")

	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	rec := httptest.NewRecorder()

	if err := client.BeginAuthorization(rec, req, "signed-state"); err != nil {
		t.Fatalf("BeginAuthorization() error = %v", err)
	}
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d", rec.Code)
	}

	location := rec.Header().Get("Location")
	redirectURL, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse redirect url: %v", err)
	}
	query := redirectURL.Query()
	if query.Get("state") != "signed-state" {
		t.Fatalf("expected state=signed-state, got %q", query.Get("state"))
	}
	if query.Get("code_challenge") == "" {
		t.Fatalf("expected code_challenge in redirect: %s", location)
	}
	if query.Get("code_challenge_method") != "S256" {
		t.Fatalf("expected code_challenge_method=S256, got %q", query.Get("code_challenge_method"))
	}

	cookies := rec.Result().Cookies()
	if !hasCookie(cookies, stateCookieName) {
		t.Fatalf("expected %s cookie", stateCookieName)
	}
	if !hasCookie(cookies, pkceCookieName) {
		t.Fatalf("expected %s cookie", pkceCookieName)
	}
}

func TestReadStateFromCookieAndQuery(t *testing.T) {
	client := mustNewSecretPostClient(t, "https://issuer.example.com")

	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	loginRec := httptest.NewRecorder()
	if err := client.BeginAuthorization(loginRec, loginReq, "signed-state"); err != nil {
		t.Fatalf("BeginAuthorization() error = %v", err)
	}

	callbackReq := httptest.NewRequest(http.MethodGet, "/auth/callback?state=signed-state", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		callbackReq.AddCookie(cookie)
	}
	callbackRec := httptest.NewRecorder()

	state, err := client.ReadState(callbackRec, callbackReq)
	if err != nil {
		t.Fatalf("ReadState() error = %v", err)
	}
	if state != "signed-state" {
		t.Fatalf("expected signed-state, got %q", state)
	}
}

func TestReadStateRejectsMismatchedQuery(t *testing.T) {
	client := mustNewSecretPostClient(t, "https://issuer.example.com")

	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	loginRec := httptest.NewRecorder()
	if err := client.BeginAuthorization(loginRec, loginReq, "signed-state"); err != nil {
		t.Fatalf("BeginAuthorization() error = %v", err)
	}

	callbackReq := httptest.NewRequest(http.MethodGet, "/auth/callback?state=wrong-state", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		callbackReq.AddCookie(cookie)
	}
	callbackRec := httptest.NewRecorder()

	if _, err := client.ReadState(callbackRec, callbackReq); err == nil {
		t.Fatal("expected state validation error")
	}
}

func TestExchangeCodeWithPKCESendsVerifier(t *testing.T) {
	var tokenRequestBody string
	oidcServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/v2/token" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		tokenRequestBody = r.Form.Encode()
		if r.Form.Get("code_verifier") == "" {
			t.Fatal("expected code_verifier in token request")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access-token",
			"refresh_token": "refresh-token",
			"id_token":      makeTestJWT(t, map[string]any{"sub": "user-123", "email": "user@example.com"}),
			"token_type":    "Bearer",
			"expires_in":    3600,
			"scope":         "openid profile email",
		})
	}))
	defer oidcServer.Close()

	client := mustNewSecretPostClient(t, oidcServer.URL)

	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	loginRec := httptest.NewRecorder()
	if err := client.BeginAuthorization(loginRec, loginReq, "signed-state"); err != nil {
		t.Fatalf("BeginAuthorization() error = %v", err)
	}

	callbackReq := httptest.NewRequest(http.MethodGet, "/auth/callback?state=signed-state", nil)
	for _, cookie := range loginRec.Result().Cookies() {
		callbackReq.AddCookie(cookie)
	}
	callbackRec := httptest.NewRecorder()

	tokenSet, err := client.ExchangeCodeWithPKCE(context.Background(), callbackRec, callbackReq, "auth-code")
	if err != nil {
		t.Fatalf("ExchangeCodeWithPKCE() error = %v", err)
	}
	if tokenSet.AccessToken != "access-token" {
		t.Fatalf("expected access-token, got %q", tokenSet.AccessToken)
	}
	if !strings.Contains(tokenRequestBody, "code_verifier=") {
		t.Fatalf("expected code_verifier in request body, got %q", tokenRequestBody)
	}
}

func TestExchangeCodeWithPKCERequiresPKCECookie(t *testing.T) {
	client := mustNewSecretPostClient(t, "https://issuer.example.com")

	req := httptest.NewRequest(http.MethodGet, "/auth/callback?state=signed-state", nil)
	rec := httptest.NewRecorder()

	if _, err := client.ExchangeCodeWithPKCE(context.Background(), rec, req, "auth-code"); err == nil {
		t.Fatal("expected missing pkce cookie error")
	}
}

func TestTokenExchangePrivateKeyJWTUsesClientAssertion(t *testing.T) {
	oidcServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/v2/token" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		if r.Form.Get("client_assertion") == "" {
			t.Fatal("expected client_assertion")
		}
		if r.Form.Get("client_assertion_type") == "" {
			t.Fatal("expected client_assertion_type")
		}
		if r.Form.Get("client_secret") != "" {
			t.Fatal("client_secret should not be sent for private_key_jwt")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "service-access-token",
			"refresh_token": "refresh-token",
			"id_token":      makeTestJWT(t, map[string]any{"sub": "user-123", "email": "user@example.com"}),
			"token_type":    "Bearer",
			"expires_in":    3600,
			"scope":         "openid profile email",
		})
	}))
	defer oidcServer.Close()

	client := mustNewPrivateJWTClient(t, oidcServer.URL)
	tokenSet, err := client.TokenExchange(context.Background(), "subject-token", "profile-service")
	if err != nil {
		t.Fatalf("TokenExchange() error = %v", err)
	}
	if tokenSet.AccessToken != "service-access-token" {
		t.Fatalf("expected service-access-token, got %q", tokenSet.AccessToken)
	}
}

func TestNewRejectsUnsupportedTokenAuthMethod(t *testing.T) {
	_, err := New(
		"https://issuer.example.com",
		"client-id",
		"client-secret",
		"http://localhost:8080/auth/callback",
		"http://localhost:7000/",
		"openid profile email",
		"unsupported",
		"",
		"",
		"state-secret",
		false,
		http.DefaultClient,
	)
	if err == nil {
		t.Fatal("expected unsupported auth method error")
	}
}

func TestFetchUserInfoSuccess(t *testing.T) {
	oidcServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oidc/v1/userinfo" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer user-access-token" {
			t.Fatalf("expected bearer token header, got %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"sub":                "user-123",
			"email":              "user@example.com",
			"name":               "User Name",
			"given_name":         "User",
			"family_name":        "Name",
			"nickname":           "username",
			"gender":             "male",
			"locale":             "en",
			"preferred_username": "user.name",
		})
	}))
	defer oidcServer.Close()

	client := mustNewSecretPostClient(t, oidcServer.URL)
	info, err := client.FetchUserInfo(context.Background(), "user-access-token")
	if err != nil {
		t.Fatalf("FetchUserInfo() error = %v", err)
	}
	if info.Subject != "user-123" || info.Email != "user@example.com" || info.Name != "User Name" || info.PreferredUsername != "user.name" {
		t.Fatalf("unexpected userinfo payload: %+v", info)
	}
	if info.GivenName != "User" || info.FamilyName != "Name" || info.Nickname != "username" || info.Gender != "male" || info.Locale != "en" {
		t.Fatalf("unexpected extended userinfo payload: %+v", info)
	}
}

func TestFetchUserInfoFailure(t *testing.T) {
	oidcServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    "internal_error",
			"message": "boom",
		})
	}))
	defer oidcServer.Close()

	client := mustNewSecretPostClient(t, oidcServer.URL)
	if _, err := client.FetchUserInfo(context.Background(), "user-access-token"); err == nil {
		t.Fatal("expected userinfo fetch error")
	}
}

func hasCookie(cookies []*http.Cookie, name string) bool {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return true
		}
	}
	return false
}

func makeTestJWT(t *testing.T, claims map[string]any) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	return header + "." + payload + "."
}

func mustNewSecretPostClient(t *testing.T, issuer string) *Client {
	t.Helper()
	client, err := New(
		issuer,
		"client-id",
		"client-secret",
		"http://localhost:8080/auth/callback",
		"http://localhost:7000/",
		"openid profile email",
		TokenAuthMethodSecretPost,
		"",
		"",
		"state-secret",
		false,
		http.DefaultClient,
	)
	if err != nil {
		t.Fatalf("create oidc client: %v", err)
	}
	return client
}

func mustNewPrivateJWTClient(t *testing.T, issuer string) *Client {
	t.Helper()
	client, err := New(
		issuer,
		"client-id",
		"",
		"http://localhost:8080/auth/callback",
		"http://localhost:7000/",
		"openid profile email",
		TokenAuthMethodPrivateKeyJWT,
		testPrivateKey,
		"test-key-id",
		"state-secret",
		false,
		http.DefaultClient,
	)
	if err != nil {
		t.Fatalf("create oidc client: %v", err)
	}
	return client
}

const testPrivateKey = `-----BEGIN PRIVATE KEY-----
MIIEvwIBADANBgkqhkiG9w0BAQEFAASCBKkwggSlAgEAAoIBAQCfaDB7pK/fmP/I
7IusSK8lTCBnPZghqIbVLt2QHYAMoEF1CaF4F4rxo2vl1Mt8gwsq4T3osQFZMvnL
YHb7KNyUoJgTjLxJQADv2u4Q3U38heAzK5Tp4ry4MCnuyJIqAPK1GiruwEq4zQrx
+WzVix8otO37SuW9tzklqlNGMiAYBL0TBKHvS5XMbjP1idBMB8erMz29w/TVQnEB
Kj0vCdZjrbVPKygptt5kcSrL5f4xCZwU+ufz7cp0GLwpRMJ+shG9YJJFBxb0itPF
sy51vAyEtdBC7jgAU96ZVeQ06nryDq1D2EpoVMElqNyL46Jo3lnKbGquGKzXzQYU
BN32/scDAgMBAAECggEBAJE/mo3PLgILo2YtQ8ekIxNVHmF0Gl7w9IrjvTdH6hmX
HI3MTLjkmtI7GmG9V/0IWvCjdInGX3grnrjWGRQZ04QKIQgPQLFuBGyJjEsJm7nx
MqztlS7YTyV1nX/aenSTkJO8WEpcJLnm+4YoxCaAMdAhrIdBY71OamALpv1bRysa
FaiCGcemT2yqZn0GqIS8O26Tz5zIqrTN2G1eSmgh7DG+7FoddMz35cute8R10xUG
hF5YU+6fcXiRQ/Kh7nlxelPGqdZFPMk7LpVHzkQKwdJ+N0P23lPDIfNsvpG1n0OP
3g5km7gHSrSU2yZ3eFl6DB9x1IFNS9BaQQuSxYJtKwECgYEA1C8jjzpXZDLvlYsV
2jlMzkrbsIrX2dzblVrNsPs2jRbjYU8mg2DUDO6lOhtxHfqZG6sO+gmWi/zvoy9l
yolGbXe1Jqx66p9fznIcecSwar8+ACa356Wk74Nt1PlBOfCMqaJnYLOLaFJa29Vy
u5ClZVzKd5AVXl7yFVd4XfLv/WECgYEAwFMMtFoasdF92c0d31rZ1uoPOtFz6xq6
uQggdm5zzkhnfwUAGqppS/u1CHcJ7T/74++jLbFTsaohGr4jEzWSGvJpomEUChy3
r25YofMclUhJ5pCEStsLtqiCR1Am6LlI8HMdBEP1QDgEC5q8bQW4+UHuew1E1zxz
osZOhe09WuMCgYEA0G9aFCnwjUqIFjQiDFP7gi8BLqTFs4uE3Wvs4W11whV42i+B
ms90nxuTjchFT3jMDOT1+mOO0wdudLRr3xEI8SIF/u6ydGaJG+j21huEXehtxIJE
aDdNFcfbDbqo+3y1ATK7MMBPMvSrsoY0hdJq127WqasNgr3sO1DIuima3SECgYEA
nkM5TyhekzlbIOHD1UsDu/D7+2DkzPE/+oePfyXBMl0unb3VqhvVbmuBO6gJiSx/
8b//PdiQkMD5YPJaFrKcuoQFHVRZk0CyfzCEyzAts0K7XXpLAvZiGztriZeRjSz7
srJnjF0H8oKmAY6hw+1Tm/n/b08p+RyL48TgVSE2vhUCgYA3BWpkD4PlCcn/FZsq
OrLFyFXI6jIaxskFtsRW1IxxIlAdZmxfB26P/2gx6VjLdxJI/RRPkJyEN2dP7CbR
BDjb565dy1O9D6+UrY70Iuwjz+OcALRBBGTaiF2pLn6IhSzNI2sy/tXX8q8dBlg9
OFCrqT/emes3KytTPfa5NZtYeQ==
-----END PRIVATE KEY-----`
