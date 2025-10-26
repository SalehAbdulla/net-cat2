package main

import (
	"fmt"
	"os"

	"net-cat/internal/constants"
	"net-cat/internal/server"
)

func main() {
	port := constants.DefaultPort
	args := os.Args[1:]
	if len(args) > 1 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}
	if len(args) == 1 {
		port = args[0]
	}
	fmt.Printf("Listening on the port :%s\n", port)

	if err := server.Run(":" + port); err != nil {
		fmt.Println("server error:", err)
	}
}
