package router

import (
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/http/handler"
)

func registerMessagesRoutes(mux *http.ServeMux, deps Dependencies) {
	m := handler.NewMessagesHandler(
		deps.Database,
		deps.Verifier,
		deps.Logger,
	)
	mux.HandleFunc("GET /api/conversations/{id}/messages", m.GetMessages)
}
