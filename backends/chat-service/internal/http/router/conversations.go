package router

import (
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/http/handler"
)

func registerConversationsRoutes(mux *http.ServeMux, deps Dependencies) {
	c := handler.NewConversationsHandler(
		deps.Database,
		deps.Verifier,
		deps.Logger,
	)
	mux.HandleFunc("POST /api/conversations", c.CreateOrGet)
	mux.HandleFunc("GET /api/v1/conversations", c.ListConversations)
	mux.HandleFunc("POST /api/v1/conversations", c.CreateOrGetSnapshot)
}
