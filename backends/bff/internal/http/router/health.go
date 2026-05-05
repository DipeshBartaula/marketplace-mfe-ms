package router

import (
	"example.com/microfrontends-and-microservices/backends/bff/internal/config"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"github.com/gin-gonic/gin"
)

func registerHealthRoutes(router *gin.Engine, cfg config.Config) {
	health := handler.NewHealthHandler(cfg)
	router.GET("/healthz", health.Healthz)
	router.GET("/readyz", health.Readyz)
	router.GET("/version", health.Version)
}
