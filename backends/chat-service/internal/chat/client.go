package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

type Client struct {
	hub            *Hub
	conn           *websocket.Conn
	userID         string
	conversationID string
	send           chan []byte
	logger         *slog.Logger
}

func NewClient(hub *Hub, conn *websocket.Conn, userID string, conversationID string, logger *slog.Logger) *Client {
	if logger == nil {
		logger = slog.Default()
	}
	return &Client{
		hub:            hub,
		conn:           conn,
		userID:         userID,
		conversationID: conversationID,
		send:           make(chan []byte, 256),
		logger:         logger,
	}
}

func (c *Client) ReadPump(database *db.Database) {
	defer func() {
		c.hub.Unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.logger.Warn("websocket client closed unexpectedly", "error", err)
			}
			break
		}

		message = bytes.TrimSpace(bytes.ReplaceAll(message, newline, space))
		if len(message) == 0 {
			continue
		}

		messageText := string(message)
		var jsonMsg struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(message, &jsonMsg); err == nil && jsonMsg.Text != "" {
			messageText = jsonMsg.Text
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		dbMsg, err := database.CreateMessage(ctx, c.conversationID, c.userID, messageText)
		cancel()
		if err != nil {
			c.logger.Error("failed to save chat message in db", "error", err)
			continue
		}

		conversation, err := database.GetConversation(context.Background(), c.conversationID)
		if err != nil {
			c.logger.Error("failed to load conversation after message", "error", err)
		}

		c.logger.Info("received client websocket message", "userID", c.userID, "roomID", c.conversationID)

		c.hub.broadcast <- BroadcastMessage{
			ConversationID: c.conversationID,
			Message:        dbMsg,
		}
		if err == nil {
			NotifyUsersAboutMessage(c.hub, database, conversation, dbMsg, c.logger)
		}
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			writer, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			_, _ = writer.Write(message)

			n := len(c.send)
			for i := 0; i < n; i++ {
				_, _ = writer.Write(newline)
				_, _ = writer.Write(<-c.send)
			}

			if err := writer.Close(); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
