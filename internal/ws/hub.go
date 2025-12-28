package ws

import (
	"context"
	"sync"

	"nhooyr.io/websocket"
)

type Client struct {
	Conn  *websocket.Conn
	Ctx   context.Context
	Watch map[string]struct{}
}

type Hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]*Client
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*websocket.Conn]*Client),
	}
}

func (h *Hub) Add(conn *websocket.Conn, ctx context.Context) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[conn] = &Client{
		Conn:  conn,
		Ctx:   ctx,
		Watch: make(map[string]struct{}),
	}
}

func (h *Hub) Remove(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, conn)
}

func (h *Hub) SetWatch(conn *websocket.Conn, keys []string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	client, ok := h.clients[conn]
	if !ok {
		return
	}

	client.Watch = make(map[string]struct{})
	for _, k := range keys {
		client.Watch[k] = struct{}{}
	}
}

func (h *Hub) BroadcastIfMatch(message []byte, changed []string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, client := range h.clients {
		for _, key := range changed {
			if _, ok := client.Watch[key]; ok {
				_ = client.Conn.Write(client.Ctx, websocket.MessageText, message)
				break
			}
		}
	}
}
