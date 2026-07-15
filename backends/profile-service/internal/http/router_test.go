package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/profile"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/zitadelassets"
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
	router := NewRouter(baseDeps(profile.NewMemoryStore(false)))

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
	router := NewRouter(baseDeps(profile.NewMemoryStore(false)))
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestGetMeAndPatchMeFlow(t *testing.T) {
	router := NewRouter(baseDeps(profile.NewMemoryStore(false)))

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
	deps := baseDeps(profile.NewMemoryStore(false))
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

func TestPutAvatarRejectsOversizedFile(t *testing.T) {
	deps := baseDeps(profile.NewMemoryStore(false))
	deps.ZitadelAssets = zitadelassets.New("https://zitadel.example.com", nil)
	deps.TokenVerifier = fakeVerifier{claims: auth.Claims{
		Subject:     "user-123",
		AccessToken: "user-token",
		Email:       "user@example.com",
		RawToken:    "token-value",
	}}
	router := NewRouter(deps)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "big.jpg")
	if err != nil {
		t.Fatalf("CreateFormFile() error = %v", err)
	}
	if _, err := part.Write(make([]byte, int(zitadelassets.MaxAvatarBytes)+1)); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/me/avatar", body)
	req.Header.Set("Authorization", "Bearer valid")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}

	var resp errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Code != "avatar_too_large" {
		t.Fatalf("expected code avatar_too_large, got %q", resp.Code)
	}
}
