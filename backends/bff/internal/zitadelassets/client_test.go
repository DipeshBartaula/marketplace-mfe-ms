package zitadelassets

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUploadMyAvatar(t *testing.T) {
	t.Parallel()

	var gotAuth string
	var gotContentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/assets/v1/users/me/avatar" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		if err := r.ParseMultipartForm(2 << 20); err != nil {
			t.Fatalf("parse multipart: %v", err)
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		defer file.Close()
		body, err := io.ReadAll(file)
		if err != nil {
			t.Fatalf("read file: %v", err)
		}
		if header.Filename != "avatar.png" || !bytes.Equal(body, []byte("png-bytes")) {
			t.Fatalf("unexpected upload payload: filename=%q body=%q", header.Filename, string(body))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := New(server.URL, server.Client())
	err := client.UploadMyAvatar(context.Background(), "user-token", "avatar.png", bytes.NewReader([]byte("png-bytes")))
	if err != nil {
		t.Fatalf("upload avatar: %v", err)
	}
	if gotAuth != "Bearer user-token" {
		t.Fatalf("expected bearer token, got %q", gotAuth)
	}
	if !strings.HasPrefix(gotContentType, "multipart/form-data") {
		t.Fatalf("expected multipart content type, got %q", gotContentType)
	}
}

func TestGetMyAvatar(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/assets/v1/users/me/avatar" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer user-token" {
			t.Fatalf("missing bearer token")
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("avatar-image"))
	}))
	defer server.Close()

	client := New(server.URL, server.Client())
	resp, err := client.GetMyAvatar(context.Background(), "user-token")
	if err != nil {
		t.Fatalf("get avatar: %v", err)
	}
	defer resp.Body.Close()
	if resp.ContentType != "image/png" {
		t.Fatalf("expected image/png, got %q", resp.ContentType)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if string(body) != "avatar-image" {
		t.Fatalf("unexpected body: %q", string(body))
	}
}
