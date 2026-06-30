package router

import (
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/messages"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/http/handler"
	"example.com/microfrontends-and-microservices/backends/bff/internal/session"
	"github.com/gin-gonic/gin"
)

func registerMessageRoutes(router *gin.Engine, sessionManager *session.Manager, listingClient listing.Client, messagesClient messages.Client) {
	messageHandler := handler.NewMessagesHandler(listingClient, messagesClient)

	protected := router.Group("/api/v1/messages")
	protected.Use(httpcore.SessionAuthMiddleware(sessionManager))
	protected.GET("/conversations", messageHandler.ListConversations)
	protected.POST("/conversations", httpcore.CSRFMiddleware(), messageHandler.CreateConversation)
	protected.GET("/conversations/:id/messages", messageHandler.GetMessages)
	protected.POST("/conversations/:id/messages", httpcore.CSRFMiddleware(), messageHandler.CreateMessage)
	protected.POST("/conversations/:id/read", httpcore.CSRFMiddleware(), messageHandler.MarkRead)
	protected.GET("/stream", messageHandler.Stream)
}
