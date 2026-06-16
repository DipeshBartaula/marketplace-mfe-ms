package router

import (
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/http/handler"
)

func registerWebsocketRoutes(mux *http.ServeMux, deps Dependencies) {
	ws := handler.NewWebsocketHandler(
		deps.Hub,
		deps.Database,
		deps.Verifier,
		deps.Logger,
		deps.Config.AllowAllOrigins,
		deps.Config.AllowedOrigins,
	)
	mux.HandleFunc("GET /api/ws", ws.ServeWS)
}
