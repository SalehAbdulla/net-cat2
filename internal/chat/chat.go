package chat

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

const maxClients = 10

const banner = "Welcome to TCP-Chat!\n" +
	"         _nnnn_\n" +
	"        dGGGGMMb\n" +
	"       @p~qp~~qMb\n" +
	"       M|@||@) M|\n" +
	"       @,----.JM|\n" +
	"      JS^\\__/  qKL\n" +
	"     dZP        qKRb\n" +
	"    dZP          qKKb\n" +
	"   fZP            SMMb\n" +
	"   HZM            MMMM\n" +
	"   FqM            MMMM\n" +
	" __| \".        |\\dS\"qML\n" +
	" |    `.       | `' \\Zq\n" +
	"_)      \\.___.,|     .'\n" +
	"\\____   )MMMMMP|   .'\n" +
	"     `-'       `--'\n" +
	"[ENTER YOUR NAME]: "

func Run(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	h := newHub()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		if h.numClients() >= maxClients {
			fmt.Fprintln(conn, "Server at capacity (10). Try later.")
			_ = conn.Close()
			continue
		}
		go handleConn(h, conn)
	}
}

// ---------------- internals ----------------

type client struct {
	conn net.Conn
	name string
	out  chan string
}

type hub struct {
	mu      sync.Mutex
	clients map[net.Conn]*client
	history []string // chat messages only (not join/leave system notices)
}

func newHub() *hub {
	return &hub{
		clients: make(map[net.Conn]*client),
		history: make([]string, 0, 1024),
	}
}

func (h *hub) numClients() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

func (h *hub) add(c *client) {
	h.mu.Lock()
	h.clients[c.conn] = c
	h.mu.Unlock()
}

func (h *hub) remove(c *client) {
	h.mu.Lock()
	delete(h.clients, c.conn)
	h.mu.Unlock()
}

func (h *hub) broadcast(line string) {
	h.mu.Lock()
	for _, c := range h.clients {
		select {
		case c.out <- line:
		default:
			// drop if writer is slow to keep server responsive
		}
	}
	h.mu.Unlock()
}

func (h *hub) appendHistory(msg string) {
	h.mu.Lock()
	h.history = append(h.history, msg)
	h.mu.Unlock()
}

func (h *hub) sendHistory(to *client) {
	h.mu.Lock()
	hist := make([]string, len(h.history))
	copy(hist, h.history)
	h.mu.Unlock()

	for _, m := range hist {
		to.out <- m
	}
}

func handleConn(h *hub, conn net.Conn) {
	br := bufio.NewReader(conn)

	// greet & ask name (must be non-empty)
	if _, err := conn.Write([]byte(banner)); err != nil {
		_ = conn.Close()
		return
	}

	var name string
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			return
		}
		name = strings.TrimSpace(line)
		if name != "" {
			break
		}
		_, _ = conn.Write([]byte("[ENTER YOUR NAME]: "))
	}

	c := &client{
		conn: conn,
		name: name,
		out:  make(chan string, 32),
	}
	h.add(c)

	// writer goroutine
	go writer(c)

	// send history first
	h.sendHistory(c)

	// notify others (system message, no timestamp per spec examples)
	h.broadcast(fmt.Sprintf("%s has joined our chat...", c.name))

	sc := bufio.NewScanner(br)
	for sc.Scan() {
		text := strings.TrimSpace(sc.Text())
		if text == "" {
			continue
		}
		ts := time.Now().Format("2006-01-02 15:04:05")
		msg := fmt.Sprintf("[%s][%s]:%s", ts, c.name, text)

		h.appendHistory(msg)
		h.broadcast(msg)
	}

	h.remove(c)
	h.broadcast(fmt.Sprintf("%s has left our chat...", c.name))
	_ = conn.Close()
}

func writer(c *client) {
	bw := bufio.NewWriter(c.conn)
	for msg := range c.out {
		if _, err := bw.WriteString(msg + "\n"); err != nil {
			return
		}
		if err := bw.Flush(); err != nil {
			return
		}
	}
}
