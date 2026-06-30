package zitadeluser

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetUserSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/users/user-123" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"user": map[string]any{
				"userId":             "user-123",
				"preferredLoginName": "akhil@example.com",
				"human": map[string]any{
					"profile": map[string]any{
						"givenName":   "Akhil",
						"familyName":  "Sajan",
						"nickName":    "akhxl",
						"displayName": "Akhil Sajan",
						"gender":      "GENDER_MALE",
					},
					"email": map[string]any{"email": "akhil@example.com"},
				},
			},
		})
	}))
	defer server.Close()

	client := New(server.URL, server.Client())
	profile, err := client.GetUser(context.Background(), "user-token", "user-123")
	if err != nil {
		t.Fatalf("GetUser() error = %v", err)
	}
	if profile.FirstName != "Akhil" || profile.Gender != "male" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
}

func TestUpdateUserUsesV2API(t *testing.T) {
	var gotMethod string
	var gotPath string
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/users/user-123":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"user": map[string]any{
					"userId":             "user-123",
					"preferredLoginName": "old@example.com",
					"human": map[string]any{
						"profile": map[string]any{
							"givenName":   "Old",
							"familyName":  "Name",
							"displayName": "Old Name",
						},
						"email": map[string]any{"email": "old@example.com"},
					},
				},
			})
		case r.Method == http.MethodPatch && r.URL.Path == "/v2/users/user-123":
			gotMethod = r.Method
			gotPath = r.URL.Path
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &gotBody)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"changeDate":"2023-01-15T01:30:15.01Z"}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := New(server.URL, server.Client())
	_, err := client.UpdateUser(context.Background(), "user-token", "user-123", UpdateProfileRequest{
		Username:    "new@example.com",
		FirstName:   "Akhil",
		LastName:    "Sajan",
		DisplayName: "Akhil Sajan",
		Gender:      "male",
	})
	if err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}
	if gotMethod != http.MethodPatch || gotPath != "/v2/users/user-123" {
		t.Fatalf("unexpected update request: %s %s", gotMethod, gotPath)
	}
	if gotBody["username"] != "new@example.com" {
		t.Fatalf("expected top-level username, got %#v", gotBody)
	}
	human, ok := gotBody["human"].(map[string]any)
	if !ok {
		t.Fatalf("expected human object, got %#v", gotBody)
	}
	profile, ok := human["profile"].(map[string]any)
	if !ok {
		t.Fatalf("expected human.profile object, got %#v", gotBody)
	}
	if profile["givenName"] != "Akhil" || profile["gender"] != "GENDER_MALE" {
		t.Fatalf("unexpected profile payload: %#v", profile)
	}
}

func TestBuildUpdatePayloadUsernameOnly(t *testing.T) {
	payload := buildUpdatePayload(UserProfile{Username: "new-login"})
	if payload["username"] != "new-login" {
		t.Fatalf("expected top-level username, got %#v", payload)
	}
	human, ok := payload["human"].(map[string]any)
	if !ok || len(human) != 0 {
		t.Fatalf("expected empty human object, got %#v", human)
	}
}
