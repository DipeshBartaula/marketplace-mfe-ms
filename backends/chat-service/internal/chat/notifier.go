package chat

import (
	"context"
	"log/slog"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
)

func NotifyUsersAboutMessage(hub *Hub, database *db.Database, conversation db.Conversation, message db.Message, logger *slog.Logger) {
	for _, userID := range []string{conversation.BuyerID, conversation.SellerID} {
		event, err := database.BuildStreamEvent(context.Background(), conversation.ID, userID, "message.created", &message)
		if err != nil {
			logger.Error("failed to build message stream event", "userID", userID, "conversationID", conversation.ID, "error", err)
			continue
		}
		hub.SendUserEvent(userID, event)
	}
}

func NotifyUserUnreadUpdated(hub *Hub, database *db.Database, conversationID, userID string, logger *slog.Logger) {
	event, err := database.BuildStreamEvent(context.Background(), conversationID, userID, "unread.updated", nil)
	if err != nil {
		logger.Error("failed to build unread stream event", "userID", userID, "conversationID", conversationID, "error", err)
		return
	}
	hub.SendUserEvent(userID, event)
}
