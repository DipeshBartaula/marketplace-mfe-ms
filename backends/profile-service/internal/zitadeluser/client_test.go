package zitadeluser

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdateHumanUserSuccess(t *testing.T) {
	var gotMethod string
	var gotPath string
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-pat" {
			t.Fatalf("unexpected auth header: %q", auth)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	client := New(server.URL, "test-pat", server.Client())
	err := client.UpdateHumanUser(context.Background(), "user-123", UpdateProfileRequest{
		Username:    "akhil@example.com",
		FirstName:   "Akhil",
		LastName:    "Sajan",
		Nickname:    "akhxl",
		DisplayName: "Akhil Sajan",
		Gender:      "male",
		Language:    "en",
	})
	if err != nil {
		t.Fatalf("UpdateHumanUser() error = %v", err)
	}
	if gotMethod != http.MethodPatch || gotPath != "/v2/users/user-123" {
		t.Fatalf("unexpected request: %s %s", gotMethod, gotPath)
	}
	if gotBody["username"] != "akhil@example.com" {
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
	payload := buildUpdatePayload(UpdateProfileRequest{Username: "new-login"})
	if payload["username"] != "new-login" {
		t.Fatalf("expected top-level username, got %#v", payload)
	}
	human, ok := payload["human"].(map[string]any)
	if !ok {
		t.Fatalf("expected human object for username-only update, got %#v", payload)
	}
	if len(human) != 0 {
		t.Fatalf("expected empty human object, got %#v", human)
	}
}

func TestToZitadelGender(t *testing.T) {
	if got := toZitadelGender("female"); got != "GENDER_FEMALE" {
		t.Fatalf("expected GENDER_FEMALE, got %q", got)
	}
}
