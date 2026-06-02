package handler

import (
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"github.com/gorilla/websocket"
)

type WebsocketHandler struct {
	hub            *chat.Hub
	logger         *slog.Logger
	allowedOrigins map[string]struct{}
	allowAll       bool
	upgrader       websocket.Upgrader
}

func NewWebsocketHandler(hub *chat.Hub, logger *slog.Logger, allowedOrigins []string, allowAll bool) *WebsocketHandler {
	if logger == nil {
		logger = slog.Default()
	}

	handler := &WebsocketHandler{
		hub:            hub,
		logger:         logger,
		allowedOrigins: make(map[string]struct{}, len(allowedOrigins)),
		allowAll:       allowAll,
	}

	for _, origin := range allowedOrigins {
		handler.allowedOrigins[strings.TrimRight(origin, "/")] = struct{}{}
	}

	handler.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     handler.checkOrigin,
	}

	return handler
}

func (h *WebsocketHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Warn("websocket upgrade failed", "error", err)
		return
	}

	client := chat.NewClient(h.hub, conn, h.logger)
	if err := h.hub.Register(client); err != nil {
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseTryAgainLater, "chat hub unavailable"),
			time.Now().Add(time.Second),
		)
		_ = conn.Close()
		return
	}

	go client.WritePump()
	go client.ReadPump()
}

func (h *WebsocketHandler) checkOrigin(r *http.Request) bool {
	if h.allowAll {
		return true
	}

	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}

	originURL, err := url.Parse(origin)
	if err != nil {
		return false
	}

	if sameHost(originURL.Host, r.Host) {
		return true
	}

	_, ok := h.allowedOrigins[strings.TrimRight(origin, "/")]
	return ok
}

func sameHost(a string, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
