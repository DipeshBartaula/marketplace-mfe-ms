package router

import (
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"github.com/gin-gonic/gin"
)

func registerChatRoutes(router *gin.Engine, deps Dependencies) {
	chatProxy, err := handler.NewChatProxy(deps.Config.ChatServiceBaseURL, "chat-service", deps.TokenProvider)
	if err != nil {
		deps.Logger.Error("failed to create chat proxy", "error", err)
		return
	}

	v1 := router.Group("/api/v1")
	chat := v1.Group("/chat")

	// Protected routes
	protected := chat.Group("/")
	protected.Use(httpcore.SessionAuthMiddleware(deps.SessionManager))
	
	protected.Any("/*path", chatProxy)
}
