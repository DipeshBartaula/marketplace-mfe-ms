package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
	httpserver "example.com/microfrontends-and-microservices/backends/chat-service/internal/http/router"
	"github.com/gorilla/websocket"
)

func setupTestEnv(t *testing.T) (*db.Database, http.Handler) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	database, err := db.NewDatabase(":memory:", logger)
	if err != nil {
		t.Fatalf("failed to initialize test database: %v", err)
	}

	if err := database.InitSchema(); err != nil {
		database.Close()
		t.Fatalf("failed to initialize schema: %v", err)
	}

	if err := database.SeedMockData(); err != nil {
		database.Close()
		t.Fatalf("failed to seed mock data: %v", err)
	}

	hub := chat.NewHub()
	go hub.Run()
	t.Cleanup(func() {
		hub.Shutdown()
		database.Close()
	})

	cfg := config.Config{
		AuthMode:          "internal",
		InternalJWTSecret: "test-jwt-secret",
		AllowAllOrigins:   true,
	}

	verifier, err := auth.NewTokenVerifier(cfg.AuthMode, cfg.InternalJWTSecret, cfg.OIDCIssuerURL, cfg.OIDCAudience)
	if err != nil {
		t.Fatalf("failed to initialize verifier: %v", err)
	}

	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:   cfg,
		Logger:   logger,
		Hub:      hub,
		Database: database,
		Verifier: verifier,
	})

	return database, router
}

func TestAPI_Conversations(t *testing.T) {
	_, router := setupTestEnv(t)
	server := httptest.NewServer(router)
	defer server.Close()

	t.Run("Create Conversation Success", func(t *testing.T) {
		reqBody := `{"listing_id": "listing-bike-123"}`
		req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/conversations", strings.NewReader(reqBody))
		req.Header.Set("Authorization", "Bearer dev-user-buyer-1")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected 200 OK, got %d", resp.StatusCode)
		}

		var conv db.Conversation
		if err := json.NewDecoder(resp.Body).Decode(&conv); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if conv.ListingID != "listing-bike-123" {
			t.Errorf("expected listing ID listing-bike-123, got %s", conv.ListingID)
		}
		if conv.BuyerID != "user-buyer-1" {
			t.Errorf("expected buyer ID user-buyer-1, got %s", conv.BuyerID)
		}
		if conv.SellerID != "user-seller-1" {
			t.Errorf("expected seller ID user-seller-1, got %s", conv.SellerID)
		}
	})

	t.Run("Create Conversation Unauthorized", func(t *testing.T) {
		reqBody := `{"listing_id": "listing-bike-123"}`
		req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/conversations", strings.NewReader(reqBody))

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401 Unauthorized, got %d", resp.StatusCode)
		}
	})
}

func TestAPI_MessageSecurity(t *testing.T) {
	database, router := setupTestEnv(t)
	server := httptest.NewServer(router)
	defer server.Close()

	ctx := context.Background()
	conv, err := database.CreateOrGetConversation(ctx, "listing-bike-123", "user-buyer-1", "user-seller-1")
	if err != nil {
		t.Fatalf("failed to seed conversation: %v", err)
	}

	_, err = database.CreateMessage(ctx, conv.ID, "user-seller-1", "Hi John! Yes, the bicycle is available.")
	if err != nil {
		t.Fatalf("failed to seed message: %v", err)
	}

	t.Run("Participant Get Messages Success", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/conversations/"+conv.ID+"/messages", nil)
		req.Header.Set("Authorization", "Bearer dev-user-buyer-1")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected 200 OK, got %d", resp.StatusCode)
		}

		var messages []db.Message
		if err := json.NewDecoder(resp.Body).Decode(&messages); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(messages) != 1 || messages[0].MessageText != "Hi John! Yes, the bicycle is available." {
			t.Errorf("unexpected message response: %v", messages)
		}
	})

	t.Run("Non-Participant Forbidden Access", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/conversations/"+conv.ID+"/messages", nil)
		req.Header.Set("Authorization", "Bearer dev-user-buyer-2")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden, got %d", resp.StatusCode)
		}
	})
}

func TestWebSocket_Broadcasting(t *testing.T) {
	database, router := setupTestEnv(t)
	server := httptest.NewServer(router)
	defer server.Close()

	ctx := context.Background()
	conv, err := database.CreateOrGetConversation(ctx, "listing-bike-123", "user-buyer-1", "user-seller-1")
	if err != nil {
		t.Fatalf("failed to seed conversation: %v", err)
	}

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/api/ws"

	t.Run("WebSocket Upgrade Missing Token", func(t *testing.T) {
		u, _ := url.Parse(wsURL)
		q := u.Query()
		q.Set("conversation_id", conv.ID)
		u.RawQuery = q.Encode()

		_, resp, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err == nil {
			t.Fatal("expected upgrade dialer to fail")
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401 Unauthorized for missing token, got %d", resp.StatusCode)
		}
	})

	t.Run("WebSocket Real-time Broadcast Success", func(t *testing.T) {
		uBuyer, _ := url.Parse(wsURL)
		qB := uBuyer.Query()
		qB.Set("token", "dev-user-buyer-1")
		qB.Set("conversation_id", conv.ID)
		uBuyer.RawQuery = qB.Encode()

		buyerConn, _, err := websocket.DefaultDialer.Dial(uBuyer.String(), nil)
		if err != nil {
			t.Fatalf("failed to dial buyer connection: %v", err)
		}
		defer buyerConn.Close()

		uSeller, _ := url.Parse(wsURL)
		qS := uSeller.Query()
		qS.Set("token", "dev-user-seller-1")
		qS.Set("conversation_id", conv.ID)
		uSeller.RawQuery = qS.Encode()

		sellerConn, _, err := websocket.DefaultDialer.Dial(uSeller.String(), nil)
		if err != nil {
			t.Fatalf("failed to dial seller connection: %v", err)
		}
		defer sellerConn.Close()

		msgText := "Is it negotiable?"
		err = buyerConn.WriteMessage(websocket.TextMessage, []byte(msgText))
		if err != nil {
			t.Fatalf("failed to send message over socket: %v", err)
		}

		_ = sellerConn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, broadcastedPayload, err := sellerConn.ReadMessage()
		if err != nil {
			t.Fatalf("failed to receive broadcast on seller side: %v", err)
		}

		var m db.Message
		if err := json.Unmarshal(broadcastedPayload, &m); err != nil {
			t.Fatalf("failed to parse broadcast JSON message: %v", err)
		}

		if m.MessageText != msgText {
			t.Errorf("expected broadcast message content %q, got %q", msgText, m.MessageText)
		}
		if m.SenderID != "user-buyer-1" {
			t.Errorf("expected sender ID user-buyer-1, got %s", m.SenderID)
		}

		messages, err := database.GetConversationMessages(ctx, conv.ID)
		if err != nil {
			t.Fatalf("failed to check database: %v", err)
		}
		if len(messages) != 1 || messages[0].MessageText != msgText {
			t.Errorf("unexpected message in db: %v", messages)
		}
	})
}
