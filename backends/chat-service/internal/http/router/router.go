package router

import (
	"log/slog"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/chat"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/config"
)

type Dependencies struct {
	Config config.Config
	Logger *slog.Logger
	Hub    *chat.Hub
}

func NewRouter(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	registerHealthRoutes(mux, deps.Config)
	registerWebsocketRoutes(mux, deps)

	return mux
}
