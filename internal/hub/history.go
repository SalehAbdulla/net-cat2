package hub

// AppendHistory stores a chat line (not system notices).
func (h *Hub) AppendHistory(line string) {
	h.mu.Lock()
	h.history = append(h.history, line)
	h.mu.Unlock()
}

// SendHistory replays past messages to a single client.
func (h *Hub) SendHistory(to chan <- string) {
	h.mu.Lock()
	hist := append([]string(nil), h.history...) // copy under lock
	h.mu.Unlock()

	for _, m := range hist {
		to <- m
	}
}
