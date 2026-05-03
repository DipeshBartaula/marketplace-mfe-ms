package router

import (
	"log/slog"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	"example.com/microfrontends-and-microservices/backends/bff/internal/config"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	Config        config.Config
	Logger        *slog.Logger
	TokenVerifier auth.TokenVerifier
	ProfileClient profile.Client
}

func NewRouter(deps Dependencies) *gin.Engine {
	router := gin.New()
	router.Use(httpcore.RequestIDMiddleware(), httpcore.LoggingMiddleware(deps.Logger), httpcore.RecoveryMiddleware(), httpcore.ErrorMiddleware())

	registerHealthRoutes(router, deps.Config)
	registerAccountRoutes(router, deps.TokenVerifier, deps.ProfileClient)

	return router
}
