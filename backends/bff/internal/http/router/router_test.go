package router

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	"example.com/microfrontends-and-microservices/backends/bff/internal/config"
)

type fakeVerifier struct {
	claims auth.Claims
	err    error
}

func (f fakeVerifier) Verify(_ context.Context, _ string) (auth.Claims, error) {
	if f.err != nil {
		return auth.Claims{}, f.err
	}
	return f.claims, nil
}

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

func baseDeps(profileClient profile.Client) Dependencies {
	return Dependencies{
		Config: config.Config{Version: "test"},
		TokenVerifier: fakeVerifier{claims: auth.Claims{
			Subject:  "user-123",
			Scope:    "openid profile",
			Email:    "user@example.com",
			RawToken: "token-value",
		}},
		ProfileClient: profileClient,
	}
}

func TestPublicEndpoints(t *testing.T) {
	router := NewRouter(baseDeps(&fakeProfileClient{}))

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

func TestProtectedEndpointRequiresAuth(t *testing.T) {
	deps := baseDeps(&fakeProfileClient{})
	router := NewRouter(deps)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestGetMePassesClaimsToProfileClient(t *testing.T) {
	fakeClient := &fakeProfileClient{getMeResponse: profile.Me{ID: "user-123", Email: "user@example.com", DisplayName: "Sahaj"}}
	router := NewRouter(baseDeps(fakeClient))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	req.Header.Set("Authorization", "Bearer valid")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%s", rec.Code, rec.Body.String())
	}
	if fakeClient.lastClaims.Subject != "user-123" {
		t.Fatalf("expected claims subject user-123, got %s", fakeClient.lastClaims.Subject)
	}
}

func TestPatchMeInvalidJSON(t *testing.T) {
	router := NewRouter(baseDeps(&fakeProfileClient{}))

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/account/me", bytes.NewBufferString("{"))
	req.Header.Set("Authorization", "Bearer valid")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestProfileClientErrorIsMappedToJSONError(t *testing.T) {
	fakeClient := &fakeProfileClient{getMeErr: &profile.APIError{StatusCode: http.StatusServiceUnavailable, Message: "down"}}
	router := NewRouter(baseDeps(fakeClient))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	req.Header.Set("Authorization", "Bearer valid")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("expected valid json error response: %v", err)
	}
	if resp["code"] == "" || resp["message"] == "" {
		t.Fatalf("expected code and message in error response: %v", resp)
	}
}

func TestTokenVerifierFailureReturnsUnauthorized(t *testing.T) {
	deps := baseDeps(&fakeProfileClient{})
	deps.TokenVerifier = fakeVerifier{err: errors.New("bad token")}
	router := NewRouter(deps)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/account/me", nil)
	req.Header.Set("Authorization", "Bearer invalid")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}
