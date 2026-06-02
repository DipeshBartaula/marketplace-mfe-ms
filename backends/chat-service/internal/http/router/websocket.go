package router

import (
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/http/handler"
)

func registerWebsocketRoutes(mux *http.ServeMux, deps Dependencies) {
	ws := handler.NewWebsocketHandler(
		deps.Hub,
		deps.Logger,
		deps.Config.AllowedOrigins,
		deps.Config.AllowAllOrigins,
	)

	mux.HandleFunc("GET /ws", ws.ServeWS)
}
