package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
)

type MessagesHandler struct {
	database *db.Database
	verifier *auth.TokenVerifier
	logger   *slog.Logger
}

func NewMessagesHandler(database *db.Database, verifier *auth.TokenVerifier, logger *slog.Logger) *MessagesHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &MessagesHandler{
		database: database,
		verifier: verifier,
		logger:   logger,
	}
}

func (h *MessagesHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	userID, err := h.verifier.Authenticate(r)
	if err != nil {
		h.logger.Warn("authentication failed", "error", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	conversationID := r.PathValue("id")
	if conversationID == "" {
		http.Error(w, "conversation id is required", http.StatusBadRequest)
		return
	}

	conversation, err := h.database.GetConversation(r.Context(), conversationID)
	if err != nil {
		h.logger.Warn("conversation lookup failed", "conversationID", conversationID, "error", err)
		http.Error(w, "conversation not found", http.StatusNotFound)
		return
	}

	if conversation.BuyerID != userID && conversation.SellerID != userID {
		h.logger.Warn("unauthorized conversation access attempt", "userID", userID, "conversationID", conversationID)
		http.Error(w, "forbidden: you are not a participant in this conversation", http.StatusForbidden)
		return
	}

	messages, err := h.database.GetConversationMessages(r.Context(), conversationID)
	if err != nil {
		h.logger.Error("failed to fetch conversation messages", "error", err)
		http.Error(w, "database retrieval error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(messages)
}
