package router

import (
	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"github.com/gin-gonic/gin"
)

func registerAccountRoutes(router *gin.Engine, verifier auth.TokenVerifier, profileClient profile.Client) {
	account := handler.NewAccountHandler(profileClient)
	protected := router.Group("/api/v1")
	protected.Use(httpcore.AuthMiddleware(verifier))
	protected.GET("/account/me", account.GetMe)
	protected.PATCH("/account/me", account.PatchMe)
}
