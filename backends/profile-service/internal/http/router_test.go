package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/profile"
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

func baseDeps(store profile.Store) Dependencies {
	return Dependencies{
		Config: config.Config{Version: "test"},
		TokenVerifier: fakeVerifier{claims: auth.Claims{
			Subject:  "user-123",
			Scope:    "openid profile",
			Email:    "user@example.com",
			RawToken: "token-value",
		}},
		ProfileStore: store,
	}
}

func TestPublicEndpoints(t *testing.T) {
	router := NewRouter(baseDeps(profile.NewMemoryStore()))

	tests := []string{"/healthz", "/readyz", "/version"}
	for _, path := range tests {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", path, rec.Code)
		}
	}
}

func TestMeEndpointsRequireAuth(t *testing.T) {
	router := NewRouter(baseDeps(profile.NewMemoryStore()))
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestGetMeAndPatchMeFlow(t *testing.T) {
	router := NewRouter(baseDeps(profile.NewMemoryStore()))

	getReq := httptest.NewRequest(http.MethodGet, "/me", nil)
	getReq.Header.Set("Authorization", "Bearer valid")
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected GET /me 200, got %d", getRec.Code)
	}

	patchBody := bytes.NewBufferString(`{"displayName":"Sahaj"}`)
	patchReq := httptest.NewRequest(http.MethodPatch, "/me", patchBody)
	patchReq.Header.Set("Authorization", "Bearer valid")
	patchReq.Header.Set("Content-Type", "application/json")
	patchRec := httptest.NewRecorder()
	router.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("expected PATCH /me 200, got %d", patchRec.Code)
	}

	var me profile.Me
	if err := json.Unmarshal(patchRec.Body.Bytes(), &me); err != nil {
		t.Fatalf("expected json response, err=%v", err)
	}
	if me.DisplayName != "Sahaj" {
		t.Fatalf("expected displayName to be persisted, got %q", me.DisplayName)
	}
}

func TestVerifierFailureReturnsUnauthorized(t *testing.T) {
	deps := baseDeps(profile.NewMemoryStore())
	deps.TokenVerifier = fakeVerifier{err: errors.New("invalid")}
	router := NewRouter(deps)

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer invalid")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}
