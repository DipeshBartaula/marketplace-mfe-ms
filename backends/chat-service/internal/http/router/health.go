package router

import (
	"net/http"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/http/handler"
)

func registerHealthRoutes(mux *http.ServeMux, version string) {
	h := handler.NewHealthHandler(version)
	mux.HandleFunc("GET /healthz", h.Healthz)
	mux.HandleFunc("GET /readyz", h.Readyz)
	mux.HandleFunc("GET /version", h.Version)
}
