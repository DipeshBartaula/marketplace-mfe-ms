package router

import (
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/chat-service/internal/http/handler"
)

func registerHealthRoutes(mux *http.ServeMux, cfg config.Config) {
	health := handler.NewHealthHandler(cfg)

	mux.HandleFunc("GET /", health.Index)
	mux.HandleFunc("GET /healthz", health.Healthz)
	mux.HandleFunc("GET /readyz", health.Readyz)
	mux.HandleFunc("GET /version", health.Version)
}
