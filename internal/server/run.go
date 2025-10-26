package server

import (
	"fmt"
	"log"
	"net"

	"net-cat/internal/constants"
	"net-cat/internal/hub"
)

func Run(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	h := hub.New()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		if h.Count() >= constants.MaxClients {
			fmt.Fprintln(conn, "Server at capacity (10). Try later.")
			_ = conn.Close()
			continue
		}
		go handleConn(h, conn)
	}
}
