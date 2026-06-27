package router

import (
	"log/slog"

	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"example.com/microfrontends-and-microservices/backends/bff/internal/zitadelassets"
	"example.com/microfrontends-and-microservices/backends/bff/internal/zitadeluser"
	"github.com/gin-gonic/gin"
)

func registerAccountRoutes(router *gin.Engine, sessionManager *session.Manager, profileClient profile.Client, oidcClient *oidcclient.Client, zitadelUser *zitadeluser.Client, zitadelAssets *zitadelassets.Client, logger *slog.Logger) {
	account := handler.NewAccountHandler(profileClient, oidcClient, zitadelUser, zitadelAssets, sessionManager, logger)
	protected := router.Group("/api/v1")
	protected.Use(httpcore.SessionAuthMiddleware(sessionManager))
	protected.GET("/account/me", account.GetMe)
	protected.PATCH("/account/me", httpcore.CSRFMiddleware(), account.PatchMe)
	protected.GET("/account/me/avatar", account.GetAvatar)
	protected.PUT("/account/me/avatar", httpcore.CSRFMiddleware(), account.PutAvatar)
}
