package http

import (
	"net/http"
	"testing"

	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/messages"
)

func TestClassifyErrorHandlesChatServiceClientErrors(t *testing.T) {
	err := &messages.APIError{StatusCode: http.StatusUnauthorized, Message: "missing authentication token"}

	got := classifyError(err)

	if got.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, got.StatusCode)
	}
	if got.Code != "chat_service_client_error" {
		t.Fatalf("expected code %q, got %q", "chat_service_client_error", got.Code)
	}
	if got.Message != "chat service rejected the request" {
		t.Fatalf("expected message %q, got %q", "chat service rejected the request", got.Message)
	}
}

func TestClassifyErrorHandlesChatServiceServerErrors(t *testing.T) {
	err := &messages.APIError{StatusCode: http.StatusInternalServerError, Message: "database transaction error"}

	got := classifyError(err)

	if got.StatusCode != http.StatusBadGateway {
		t.Fatalf("expected status %d, got %d", http.StatusBadGateway, got.StatusCode)
	}
	if got.Code != "chat_service_error" {
		t.Fatalf("expected code %q, got %q", "chat_service_error", got.Code)
	}
	if got.Message != "chat service unavailable" {
		t.Fatalf("expected message %q, got %q", "chat service unavailable", got.Message)
	}
}
