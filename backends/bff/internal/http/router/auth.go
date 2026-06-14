package router

import (
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"github.com/gin-gonic/gin"
)

func registerAuthRoutes(router *gin.Engine, deps Dependencies) {
	authHandler := handler.NewAuthHandler(
		deps.OIDCClient,
		deps.SessionManager,
		deps.Logger,
		deps.Config.OIDCStateSigningSecret,
		deps.Config.DefaultReturnTo,
		deps.Config.SessionCookieSecure,
		deps.Config.SessionAbsoluteTTL,
	)

	router.GET("/auth/login", authHandler.Login)
	router.GET("/auth/callback", authHandler.Callback)

	protected := router.Group("/auth")
	protected.Use(httpcore.SessionAuthMiddleware(deps.SessionManager))
	protected.POST("/logout", httpcore.CSRFMiddleware(), authHandler.Logout)
}
