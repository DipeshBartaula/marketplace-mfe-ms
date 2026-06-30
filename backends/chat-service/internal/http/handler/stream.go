package handler

import (
	"log/slog"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"github.com/gorilla/websocket"
)

type StreamHandler struct {
	hub      *chat.Hub
	verifier *auth.TokenVerifier
	logger   *slog.Logger
	upgrader websocket.Upgrader
}

func NewStreamHandler(hub *chat.Hub, verifier *auth.TokenVerifier, logger *slog.Logger, allowAll bool, allowedOrigins []string) *StreamHandler {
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

	return &StreamHandler{
		hub:      hub,
		verifier: verifier,
		logger:   logger,
		upgrader: upgrader,
	}
}

func (h *StreamHandler) ServeStream(w http.ResponseWriter, r *http.Request) {
	userID, err := h.verifier.Authenticate(r)
	if err != nil {
		h.logger.Warn("stream auth failed", "error", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("failed to upgrade HTTP connection to stream websocket", "error", err)
		return
	}

	clientLogger := h.logger.With("userID", userID, "stream", true)
	client := chat.NewStreamClient(h.hub, conn, userID, clientLogger)
	h.hub.RegisterStream(client)
	go client.WritePump()
	go client.ReadPump()
}
