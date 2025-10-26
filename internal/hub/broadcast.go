package hub

func (h *Hub) Broadcast(line string) {
	h.mu.Lock()
	for _, c := range h.clients {
		select {
		case c.Out <- line:
		default:
		}
	}
	h.mu.Unlock()
}
