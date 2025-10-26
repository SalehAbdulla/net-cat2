package client

import "net"


type Client struct {
	Conn net.Conn
	Name string
	Out  chan string
}

func New(conn net.Conn, name string) *Client {
	return &Client{
		Conn: conn,
		Name: name,
		Out:  make(chan string, 32),
	}
}
