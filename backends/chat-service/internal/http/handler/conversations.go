package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
)

type ConversationsHandler struct {
	database *db.Database
	verifier *auth.TokenVerifier
	logger   *slog.Logger
}

func NewConversationsHandler(database *db.Database, verifier *auth.TokenVerifier, logger *slog.Logger) *ConversationsHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &ConversationsHandler{
		database: database,
		verifier: verifier,
		logger:   logger,
	}
}

func (h *ConversationsHandler) CreateOrGet(w http.ResponseWriter, r *http.Request) {
	buyerID, err := h.verifier.Authenticate(r)
	if err != nil {
		h.logger.Warn("authentication failed", "error", err)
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
	if body.ListingID == "" {
		http.Error(w, "listing_id is required", http.StatusBadRequest)
		return
	}

	listing, err := h.database.GetListing(r.Context(), body.ListingID)
	if err != nil {
		h.logger.Warn("listing resolution failed", "listingID", body.ListingID, "error", err)
		http.Error(w, fmt.Sprintf("listing not found: %s", body.ListingID), http.StatusNotFound)
		return
	}

	conversation, err := h.database.CreateOrGetConversation(r.Context(), listing.ID, buyerID, listing.SellerID)
	if err != nil {
		h.logger.Error("failed to create or get conversation", "error", err)
		http.Error(w, "database transaction error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(conversation)
}

func (h *ConversationsHandler) CreateOrGetSnapshot(w http.ResponseWriter, r *http.Request) {
	buyerID, err := h.verifier.Authenticate(r)
	if err != nil {
		h.logger.Warn("authentication failed", "error", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var body db.ConversationCreateInput
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if body.ListingID == "" || body.SellerID == "" {
		http.Error(w, "listing_id and seller_id are required", http.StatusBadRequest)
		return
	}

	summary, err := h.database.CreateOrGetConversationWithSnapshot(r.Context(), buyerID, body)
	if err != nil {
		h.logger.Error("failed to create or get snapshot conversation", "error", err)
		http.Error(w, "database transaction error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(summary)
}

func (h *ConversationsHandler) ListConversations(w http.ResponseWriter, r *http.Request) {
	userID, err := h.verifier.Authenticate(r)
	if err != nil {
		h.logger.Warn("authentication failed", "error", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	conversations, err := h.database.ListConversations(r.Context(), userID)
	if err != nil {
		h.logger.Error("failed to list conversations", "userID", userID, "error", err)
		http.Error(w, "database retrieval error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(conversations)
}
