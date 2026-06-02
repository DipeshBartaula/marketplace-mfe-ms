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

	"github.com/gorilla/websocket"
)

// setupTestEnv sets up an in-memory database and router for testing.
func setupTestEnv(t *testing.T) (*Database, *http.ServeMux) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))

	db, err := NewDatabase(":memory:", logger)
	if err != nil {
		t.Fatalf("failed to initialize test database: %v", err)
	}

	if err := db.InitSchema(); err != nil {
		db.Close()
		t.Fatalf("failed to initialize test database schema: %v", err)
	}

	if err := db.SeedMockData(); err != nil {
		db.Close()
		t.Fatalf("failed to seed test mock data: %v", err)
	}

	hub := NewHub()
	go hub.Run()
	t.Cleanup(func() {
		hub.Shutdown()
		db.Close()
	})

	verifier := &TokenVerifier{
		authMode:  "internal",
		jwtSecret: "test-jwt-secret",
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/conversations", func(w http.ResponseWriter, r *http.Request) {
		buyerID, err := verifier.Authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		var body struct {
			ListingID string `json:"listing_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		listing, err := db.GetListing(r.Context(), body.ListingID)
		if err != nil {
			http.Error(w, "listing not found", http.StatusNotFound)
			return
		}

		conversation, err := db.CreateOrGetConversation(r.Context(), listing.ID, buyerID, listing.SellerID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(conversation)
	})

	mux.HandleFunc("GET /api/conversations/{id}/messages", func(w http.ResponseWriter, r *http.Request) {
		userID, err := verifier.Authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		conversationID := r.PathValue("id")
		conversation, err := db.GetConversation(r.Context(), conversationID)
		if err != nil {
			http.Error(w, "conversation not found", http.StatusNotFound)
			return
		}

		if conversation.BuyerID != userID && conversation.SellerID != userID {
			http.Error(w, "forbidden: not participant", http.StatusForbidden)
			return
		}

		messages, err := db.GetConversationMessages(r.Context(), conversationID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(messages)
	})

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	mux.HandleFunc("GET /api/ws", func(w http.ResponseWriter, r *http.Request) {
		userID, err := verifier.Authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		conversationID := r.URL.Query().Get("conversation_id")
		conversation, err := db.GetConversation(r.Context(), conversationID)
		if err != nil {
			http.Error(w, "conversation not found", http.StatusNotFound)
			return
		}

		if conversation.BuyerID != userID && conversation.SellerID != userID {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		client := &Client{
			hub:            hub,
			conn:           conn,
			userID:         userID,
			conversationID: conversationID,
			send:           make(chan []byte, 256),
			logger:         logger,
		}

		hub.register <- client

		go client.WritePump()
		go client.ReadPump(db)
	})

	return db, mux
}

// TestAPI_Conversations verifies conversation upsert rules, database seller resolutions, and auth.
func TestAPI_Conversations(t *testing.T) {
	_, mux := setupTestEnv(t)
	server := httptest.NewServer(mux)
	defer server.Close()

	// 1. Success Case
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

		var conv Conversation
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
			t.Errorf("expected seller ID user-seller-1 (resolved from db), got %s", conv.SellerID)
		}
		if conv.ID == "" {
			t.Error("expected generated conversation ID UUID, got empty")
		}
	})

	// 2. Missing Auth Token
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

	// 3. Non-existent Listing
	t.Run("Create Conversation Invalid Listing ID", func(t *testing.T) {
		reqBody := `{"listing_id": "listing-nonexistent"}`
		req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/conversations", strings.NewReader(reqBody))
		req.Header.Set("Authorization", "Bearer dev-user-buyer-1")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("expected 404 Not Found, got %d", resp.StatusCode)
		}
	})
}

// TestAPI_MessageSecurity validates history retrieval and participant validation (403 check).
func TestAPI_MessageSecurity(t *testing.T) {
	db, mux := setupTestEnv(t)
	server := httptest.NewServer(mux)
	defer server.Close()

	ctx := context.Background()
	conv, err := db.CreateOrGetConversation(ctx, "listing-bike-123", "user-buyer-1", "user-seller-1")
	if err != nil {
		t.Fatalf("failed to seed conversation: %v", err)
	}

	_, err = db.CreateMessage(ctx, conv.ID, "user-seller-1", "Hi John! Yes, the bicycle is available.")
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

		var messages []Message
		if err := json.NewDecoder(resp.Body).Decode(&messages); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(messages) != 1 {
			t.Errorf("expected 1 message, got %d", len(messages))
		} else if messages[0].MessageText != "Hi John! Yes, the bicycle is available." {
			t.Errorf("unexpected message text: %s", messages[0].MessageText)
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

// TestWebSocket_Broadcasting verifies real-time socket connections, upgrades, and room broadcasts.
func TestWebSocket_Broadcasting(t *testing.T) {
	db, mux := setupTestEnv(t)
	server := httptest.NewServer(mux)
	defer server.Close()

	ctx := context.Background()
	conv, err := db.CreateOrGetConversation(ctx, "listing-bike-123", "user-buyer-1", "user-seller-1")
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

	t.Run("WebSocket Upgrade Forbidden for Non-Participant", func(t *testing.T) {
		u, _ := url.Parse(wsURL)
		q := u.Query()
		q.Set("token", "dev-user-buyer-2")
		q.Set("conversation_id", conv.ID)
		u.RawQuery = q.Encode()

		_, resp, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err == nil {
			t.Fatal("expected upgrade dialer to fail")
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden for non-participant token, got %d", resp.StatusCode)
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

		var m Message
		if err := json.Unmarshal(broadcastedPayload, &m); err != nil {
			t.Fatalf("failed to parse broadcast JSON message: %v", err)
		}

		if m.MessageText != msgText {
			t.Errorf("expected broadcast message content %q, got %q", msgText, m.MessageText)
		}
		if m.SenderID != "user-buyer-1" {
			t.Errorf("expected sender ID user-buyer-1, got %s", m.SenderID)
		}

		_ = buyerConn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, buyerPayload, err := buyerConn.ReadMessage()
		if err != nil {
			t.Fatalf("failed to receive broadcast on buyer side: %v", err)
		}

		var mBuyer Message
		_ = json.Unmarshal(buyerPayload, &mBuyer)
		if mBuyer.ID != m.ID || mBuyer.MessageText != msgText {
			t.Errorf("buyer self-broadcast mismatch")
		}

		messages, err := db.GetConversationMessages(ctx, conv.ID)
		if err != nil {
			t.Fatalf("failed to check database: %v", err)
		}
		if len(messages) != 1 {
			t.Fatalf("expected 1 message in database, got %d", len(messages))
		}
		if messages[0].MessageText != msgText {
			t.Errorf("expected message in db to be %q, got %q", msgText, messages[0].MessageText)
		}
	})
}
