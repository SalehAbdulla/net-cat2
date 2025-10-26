package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"net-cat/internal/client"
	"net-cat/internal/constants"
	"net-cat/internal/hub"
)

func handleConn(h *hub.Hub, conn net.Conn) {
	br := bufio.NewReader(conn)

	// Banner & name prompt
	if _, err := conn.Write([]byte(constants.LinuxBanner)); err != nil {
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

	cl := client.New(conn, name)
	h.Add(cl)

	// per-client writer goroutine
	go cl.Writer()

	// history first, then join notice
	h.SendHistory(cl.Out)
	h.Broadcast(fmt.Sprintf("%s has joined our chat...", cl.Name))

	// message loop
	sc := bufio.NewScanner(br)
	for sc.Scan() {
		txt := strings.TrimSpace(sc.Text())
		if txt == "" {
			continue // do not broadcast empty messages
		}
		msg := fmt.Sprintf("[%s][%s]:%s",
			time.Now().Format("2006-01-02 15:04:05"),
			cl.Name,
			txt,
		)
		h.AppendHistory(msg)
		h.Broadcast(msg)
	}

	// cleanup
	h.Remove(cl)
	h.Broadcast(fmt.Sprintf("%s has left our chat...", cl.Name))
	_ = conn.Close()
}
