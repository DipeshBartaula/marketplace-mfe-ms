package router

import (
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"github.com/gin-gonic/gin"
)

func registerAccountRoutes(router *gin.Engine, sessionManager *session.Manager, profileClient profile.Client, oidcClient *oidcclient.Client) {
	account := handler.NewAccountHandler(profileClient, oidcClient)
	protected := router.Group("/api/v1")
	protected.Use(httpcore.SessionAuthMiddleware(sessionManager))
	protected.GET("/account/me", account.GetMe)
	protected.PATCH("/account/me", httpcore.CSRFMiddleware(), account.PatchMe)
}
