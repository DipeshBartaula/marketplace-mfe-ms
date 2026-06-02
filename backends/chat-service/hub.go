package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"time"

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

type BroadcastMessage struct {
	ConversationID string  `json:"conversation_id"`
	Message        Message `json:"message"`
}

type Client struct {
	hub            *Hub
	conn           *websocket.Conn
	userID         string
	conversationID string
	send           chan []byte
	logger         *slog.Logger
}

type Hub struct {
	// rooms maps conversation_id to active clients in the chat room
	rooms      map[string]map[*Client]bool
	broadcast  chan BroadcastMessage
	register   chan *Client
	unregister chan *Client
	done       chan struct{}
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		broadcast:  make(chan BroadcastMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		done:       make(chan struct{}),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case <-h.done:
			h.closeAll()
			return
		case client := <-h.register:
			room := client.conversationID
			if h.rooms[room] == nil {
				h.rooms[room] = make(map[*Client]bool)
			}
			h.rooms[room][client] = true
			client.logger.Info("client successfully registered in room", "userID", client.userID, "roomID", room, "activeInRoom", len(h.rooms[room]))
		case client := <-h.unregister:
			room := client.conversationID
			if clients, ok := h.rooms[room]; ok {
				if _, exists := clients[client]; exists {
					delete(clients, client)
					close(client.send)
					client.logger.Info("client unregistered from room", "userID", client.userID, "roomID", room)
					if len(clients) == 0 {
						delete(h.rooms, room)
					}
				}
			}
		case msg := <-h.broadcast:
			payload, err := json.Marshal(msg.Message)
			if err != nil {
				slog.Error("failed to marshal broadcast message", "error", err)
				continue
			}

			if clients, ok := h.rooms[msg.ConversationID]; ok {
				for client := range clients {
					select {
					case client.send <- payload:
					default:
						h.removeClientInline(client)
					}
				}
			}
		}
	}
}

func (h *Hub) Shutdown() {
	close(h.done)
}

func (h *Hub) removeClientInline(client *Client) {
	room := client.conversationID
	if clients, ok := h.rooms[room]; ok {
		if _, exists := clients[client]; exists {
			delete(clients, client)
			close(client.send)
			_ = client.conn.Close()
			if len(clients) == 0 {
				delete(h.rooms, room)
			}
		}
	}
}

func (h *Hub) closeAll() {
	for room, clients := range h.rooms {
		for client := range clients {
			close(client.send)
			_ = client.conn.Close()
		}
		delete(h.rooms, room)
	}
	slog.Info("hub shutdown complete: closed all rooms and clients")
}

func (c *Client) ReadPump(db *Database) {
	defer func() {
		c.hub.unregister <- c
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
		dbMsg, err := db.CreateMessage(ctx, c.conversationID, c.userID, messageText)
		cancel()
		if err != nil {
			c.logger.Error("failed to save chat message in db", "error", err)
			continue
		}

		c.logger.Info("received client websocket message", "userID", c.userID, "roomID", c.conversationID)

		c.hub.broadcast <- BroadcastMessage{
			ConversationID: c.conversationID,
			Message:        dbMsg,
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
