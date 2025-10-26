package hub

import (
	"net-cat/internal/client"
)

func (h *Hub) Count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

func (h *Hub) Add(c *client.Client) {
	h.mu.Lock()
	h.clients[c.Conn] = c
	h.mu.Unlock()
}

func (h *Hub) Remove(c *client.Client) {
	h.mu.Lock()
	delete(h.clients, c.Conn)
	h.mu.Unlock()
}
