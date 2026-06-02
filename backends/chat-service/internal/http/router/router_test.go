package router

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/config"
)

func TestPublicEndpoints(t *testing.T) {
	hub := chat.NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
	go hub.Run()
	t.Cleanup(hub.Shutdown)

	router := NewRouter(Dependencies{
		Config: config.Config{Port: "8082", Version: "dev"},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Hub:    hub,
	})

	tests := []struct {
		name       string
		path       string
		expectCode int
		expectBody string
	}{
		{name: "index", path: "/", expectCode: http.StatusOK, expectBody: `"service":"chat-service"`},
		{name: "healthz", path: "/healthz", expectCode: http.StatusOK, expectBody: `"status":"ok"`},
		{name: "readyz", path: "/readyz", expectCode: http.StatusOK, expectBody: `"status":"ready"`},
		{name: "version", path: "/version", expectCode: http.StatusOK, expectBody: `"version":"dev"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.expectCode {
				t.Fatalf("expected %d, got %d", tc.expectCode, rec.Code)
			}

			if got := rec.Body.String(); !strings.Contains(got, tc.expectBody) {
				t.Fatalf("expected response body to contain %q, got %q", tc.expectBody, got)
			}
		})
	}
}
