package handler

import (
	"log/slog"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
	"github.com/gorilla/websocket"
)

type WebsocketHandler struct {
	hub       *chat.Hub
	database  *db.Database
	verifier  *auth.TokenVerifier
	logger    *slog.Logger
	upgrader  websocket.Upgrader
}

func NewWebsocketHandler(hub *chat.Hub, database *db.Database, verifier *auth.TokenVerifier, logger *slog.Logger, allowAll bool, allowedOrigins []string) *WebsocketHandler {
	if logger == nil {
		logger = slog.Default()
	}

	allowedMap := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowedMap[origin] = struct{}{}
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin: func(r *http.Request) bool {
			if allowAll {
				return true
			}
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			_, ok := allowedMap[origin]
			return ok
		},
	}

	return &WebsocketHandler{
		hub:      hub,
		database: database,
		verifier: verifier,
		logger:   logger,
		upgrader: upgrader,
	}
}

func (h *WebsocketHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	userID, err := h.verifier.Authenticate(r)
	if err != nil {
		h.logger.Warn("websocket auth failed", "error", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	conversationID := r.URL.Query().Get("conversation_id")
	if conversationID == "" {
		http.Error(w, "missing conversation_id query parameter", http.StatusBadRequest)
		return
	}

	conversation, err := h.database.GetConversation(r.Context(), conversationID)
	if err != nil {
		h.logger.Warn("websocket room lookup failed", "conversationID", conversationID, "error", err)
		http.Error(w, "conversation not found", http.StatusNotFound)
		return
	}

	if conversation.BuyerID != userID && conversation.SellerID != userID {
		h.logger.Warn("forbidden websocket access attempt", "userID", userID, "conversationID", conversationID)
		http.Error(w, "forbidden: not a participant", http.StatusForbidden)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("failed to upgrade HTTP connection to WebSocket", "error", err)
		return
	}

	clientLogger := h.logger.With("userID", userID, "conversationID", conversationID)
	client := chat.NewClient(h.hub, conn, userID, conversationID, clientLogger)

	h.hub.Register(client)

	go client.WritePump()
	go client.ReadPump(h.database)
}
