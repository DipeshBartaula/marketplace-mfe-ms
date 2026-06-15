package chat

import (
	"encoding/json"
	"log/slog"

	"example.com/microfrontends-and-microservices/backends/chat-service/internal/db"
)

type BroadcastMessage struct {
	ConversationID string     `json:"conversation_id"`
	Message        db.Message `json:"message"`
}

type Hub struct {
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

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(msg BroadcastMessage) {
	h.broadcast <- msg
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
