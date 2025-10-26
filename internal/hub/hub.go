package hub

import (
	"net"
	"sync"

	"net-cat/internal/client"
)

// Hub manages connected clients and chat history.
type Hub struct {
	mu      sync.Mutex
	clients map[net.Conn]*client.Client
	history []string
}

func New() *Hub {
	return &Hub{
		clients: make(map[net.Conn]*client.Client),
		history: make([]string, 0, 1024),
	}
}
