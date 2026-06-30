package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
)

type MessagesHandler struct {
	database *db.Database
	verifier *auth.TokenVerifier
	hub      *chat.Hub
	logger   *slog.Logger
}

func NewMessagesHandler(database *db.Database, verifier *auth.TokenVerifier, hub *chat.Hub, logger *slog.Logger) *MessagesHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &MessagesHandler{
		database: database,
		verifier: verifier,
		hub:      hub,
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

	limit := 50
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, parseErr := strconv.Atoi(limitStr); parseErr == nil && parsed > 0 {
			limit = parsed
		}
	}
	before := r.URL.Query().Get("before")

	messages, err := h.database.GetConversationMessages(r.Context(), conversationID, db.MessageQuery{
		Limit:  limit,
		Before: before,
	})
	if err != nil {
		h.logger.Error("failed to fetch conversation messages", "error", err)
		http.Error(w, "database retrieval error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(messages)
}

func (h *MessagesHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	userID, conversation, ok := h.authenticateConversationParticipant(w, r)
	if !ok {
		return
	}

	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Text == "" {
		http.Error(w, "text is required", http.StatusBadRequest)
		return
	}

	message, err := h.database.CreateMessage(r.Context(), conversation.ID, userID, body.Text)
	if err != nil {
		h.logger.Error("failed to create message", "conversationID", conversation.ID, "error", err)
		http.Error(w, "database write error", http.StatusInternalServerError)
		return
	}

	h.hub.Broadcast(chat.BroadcastMessage{
		ConversationID: conversation.ID,
		Message:        message,
	})
	chat.NotifyUsersAboutMessage(h.hub, h.database, conversation, message, h.logger)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(message)
}

func (h *MessagesHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	userID, conversation, ok := h.authenticateConversationParticipant(w, r)
	if !ok {
		return
	}

	if _, err := h.database.MarkConversationRead(r.Context(), conversation.ID, userID); err != nil {
		h.logger.Error("failed to mark conversation read", "conversationID", conversation.ID, "userID", userID, "error", err)
		http.Error(w, "database write error", http.StatusInternalServerError)
		return
	}

	chat.NotifyUserUnreadUpdated(h.hub, h.database, conversation.ID, userID, h.logger)

	summary, err := h.database.GetConversationSummary(r.Context(), conversation.ID, userID)
	if err != nil {
		h.logger.Error("failed to load conversation summary after mark read", "conversationID", conversation.ID, "userID", userID, "error", err)
		http.Error(w, "database retrieval error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(summary)
}

func (h *MessagesHandler) authenticateConversationParticipant(w http.ResponseWriter, r *http.Request) (string, db.Conversation, bool) {
	userID, err := h.verifier.Authenticate(r)
	if err != nil {
		h.logger.Warn("authentication failed", "error", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return "", db.Conversation{}, false
	}

	conversationID := r.PathValue("id")
	if conversationID == "" {
		http.Error(w, "conversation id is required", http.StatusBadRequest)
		return "", db.Conversation{}, false
	}

	conversation, err := h.database.GetConversation(r.Context(), conversationID)
	if err != nil {
		h.logger.Warn("conversation lookup failed", "conversationID", conversationID, "error", err)
		http.Error(w, "conversation not found", http.StatusNotFound)
		return "", db.Conversation{}, false
	}

	if conversation.BuyerID != userID && conversation.SellerID != userID {
		h.logger.Warn("unauthorized conversation access attempt", "userID", userID, "conversationID", conversationID)
		http.Error(w, "forbidden: you are not a participant in this conversation", http.StatusForbidden)
		return "", db.Conversation{}, false
	}

	return userID, conversation, true
}
