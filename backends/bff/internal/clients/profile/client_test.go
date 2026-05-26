package profile

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
)

type fakeTokenProvider struct {
	token string
	err   error
}

func (f fakeTokenProvider) TokenForAudience(_ context.Context, _ string, _ auth.Claims) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.token, nil
}

func TestClientUsesServiceToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer service-token" {
			t.Fatalf("expected service token auth header, got %s", r.Header.Get("Authorization"))
		}
		_ = json.NewEncoder(w).Encode(Me{ID: "user-123", Email: "u@example.com", DisplayName: "U"})
	}))
	defer server.Close()

	client := NewHTTPClient(server.URL, "profile-service", fakeTokenProvider{token: "service-token"}, server.Client())
	me, err := client.GetMe(context.Background(), auth.Claims{Subject: "user-123", AccessToken: "user-token"})
	if err != nil {
		t.Fatalf("GetMe() err = %v", err)
	}
	if me.ID != "user-123" {
		t.Fatalf("expected id user-123, got %s", me.ID)
	}
}
