package http

import (
	"log/slog"
	"net/http"

	"example.com/microfrontends-and-microservices/backends/profile-service/internal/auth"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/config"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/profile"
	"example.com/microfrontends-and-microservices/backends/profile-service/internal/zitadelassets"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	Config        config.Config
	Logger        *slog.Logger
	TokenVerifier auth.TokenVerifier
	ProfileStore  profile.Store
	ZitadelAssets *zitadelassets.Client
}

func NewRouter(deps Dependencies) http.Handler {
	router := chi.NewRouter()
	router.Use(chimiddleware.RealIP)
	router.Use(RequestIDMiddleware)
	router.Use(LoggingMiddleware(deps.Logger))
	router.Use(RecoveryMiddleware)

	health := NewHealthHandler(deps.Config)
	router.Get("/healthz", health.Healthz)
	router.Get("/readyz", health.Readyz)
	router.Get("/version", health.Version)

	profileHandler := NewProfileHandler(deps.ProfileStore, deps.ZitadelAssets, deps.Logger)
	router.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(deps.TokenVerifier))
		r.Get("/me", profileHandler.GetMe)
		r.Patch("/me", profileHandler.PatchMe)
		r.Get("/me/avatar", profileHandler.GetAvatar)
		r.Put("/me/avatar", profileHandler.PutAvatar)
	})

	return router
}
