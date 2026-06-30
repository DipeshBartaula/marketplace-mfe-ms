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

type UserEventBroadcast struct {
	UserID string
	Event  any
}

type Hub struct {
	rooms            map[string]map[*Client]bool
	userStreams      map[string]map[*StreamClient]bool
	broadcast        chan BroadcastMessage
	register         chan *Client
	unregister       chan *Client
	registerStream   chan *StreamClient
	unregisterStream chan *StreamClient
	userBroadcast    chan UserEventBroadcast
	done             chan struct{}
}

func NewHub() *Hub {
	return &Hub{
		rooms:            make(map[string]map[*Client]bool),
		userStreams:      make(map[string]map[*StreamClient]bool),
		broadcast:        make(chan BroadcastMessage),
		register:         make(chan *Client),
		unregister:       make(chan *Client),
		registerStream:   make(chan *StreamClient),
		unregisterStream: make(chan *StreamClient),
		userBroadcast:    make(chan UserEventBroadcast),
		done:             make(chan struct{}),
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
			h.removeRoomClientInline(client)
		case client := <-h.registerStream:
			if h.userStreams[client.userID] == nil {
				h.userStreams[client.userID] = make(map[*StreamClient]bool)
			}
			h.userStreams[client.userID][client] = true
			client.logger.Info("user stream registered", "userID", client.userID, "activeStreams", len(h.userStreams[client.userID]))
		case client := <-h.unregisterStream:
			h.removeStreamClientInline(client)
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
						h.removeRoomClientInline(client)
					}
				}
			}
		case event := <-h.userBroadcast:
			payload, err := json.Marshal(event.Event)
			if err != nil {
				slog.Error("failed to marshal user stream event", "error", err)
				continue
			}
			if clients, ok := h.userStreams[event.UserID]; ok {
				for client := range clients {
					select {
					case client.send <- payload:
					default:
						h.removeStreamClientInline(client)
					}
				}
			}
		}
	}
}

func (h *Hub) Register(client *Client) {
	select {
	case h.register <- client:
	case <-h.done:
	}
}

func (h *Hub) Unregister(client *Client) {
	select {
	case h.unregister <- client:
	case <-h.done:
		h.removeRoomClientInline(client)
	}
}

func (h *Hub) RegisterStream(client *StreamClient) {
	select {
	case h.registerStream <- client:
	case <-h.done:
	}
}

func (h *Hub) UnregisterStream(client *StreamClient) {
	select {
	case h.unregisterStream <- client:
	case <-h.done:
		h.removeStreamClientInline(client)
	}
}

func (h *Hub) Broadcast(msg BroadcastMessage) {
	select {
	case h.broadcast <- msg:
	case <-h.done:
	}
}

func (h *Hub) SendUserEvent(userID string, event any) {
	select {
	case h.userBroadcast <- UserEventBroadcast{
		UserID: userID,
		Event:  event,
	}:
	case <-h.done:
	}
}

func (h *Hub) Shutdown() {
	close(h.done)
}

func (h *Hub) removeRoomClientInline(client *Client) {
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
}

func (h *Hub) removeStreamClientInline(client *StreamClient) {
	if clients, ok := h.userStreams[client.userID]; ok {
		if _, exists := clients[client]; exists {
			delete(clients, client)
			close(client.send)
			client.logger.Info("user stream unregistered", "userID", client.userID)
			if len(clients) == 0 {
				delete(h.userStreams, client.userID)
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
	for userID, clients := range h.userStreams {
		for client := range clients {
			close(client.send)
			_ = client.conn.Close()
		}
		delete(h.userStreams, userID)
	}
	slog.Info("hub shutdown complete: closed all rooms and streams")
}
