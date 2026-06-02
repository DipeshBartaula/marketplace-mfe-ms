package chat

import (
	"errors"
	"log/slog"
	"sync"
)

var ErrHubClosed = errors.New("chat hub is closed")

type Hub struct {
	logger     *slog.Logger
	clients    map[*Client]struct{}
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	done       chan struct{}
	closeOnce  sync.Once
}

func NewHub(logger *slog.Logger) *Hub {
	if logger == nil {
		logger = slog.Default()
	}

	return &Hub{
		logger:     logger,
		clients:    make(map[*Client]struct{}),
		broadcast:  make(chan []byte),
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
			h.clients[client] = struct{}{}
			h.logger.Info("client connected", "clients", len(h.clients))
		case client := <-h.unregister:
			h.removeClient(client)
		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					h.removeClient(client)
				}
			}
		}
	}
}

func (h *Hub) Shutdown() {
	h.closeOnce.Do(func() {
		close(h.done)
	})
}

func (h *Hub) Register(client *Client) error {
	select {
	case <-h.done:
		return ErrHubClosed
	case h.register <- client:
		return nil
	}
}

func (h *Hub) Unregister(client *Client) error {
	select {
	case <-h.done:
		return ErrHubClosed
	case h.unregister <- client:
		return nil
	}
}

func (h *Hub) Broadcast(message []byte) error {
	select {
	case <-h.done:
		return ErrHubClosed
	case h.broadcast <- message:
		return nil
	}
}

func (h *Hub) removeClient(client *Client) {
	if _, ok := h.clients[client]; !ok {
		return
	}

	delete(h.clients, client)
	close(client.send)
	_ = client.conn.Close()
	h.logger.Info("client disconnected", "clients", len(h.clients))
}

func (h *Hub) closeAll() {
	for client := range h.clients {
		close(client.send)
		_ = client.conn.Close()
		delete(h.clients, client)
	}
	h.logger.Info("hub stopped")
}
