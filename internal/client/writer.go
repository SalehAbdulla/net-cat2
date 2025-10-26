package client

import (
	"bufio"
)

func (c *Client) Writer() {
	bw := bufio.NewWriter(c.Conn)
	for msg := range c.Out {
		if _, err := bw.WriteString(msg + "\n"); err != nil {
			return
		}
		if err := bw.Flush(); err != nil {
			return
		}
	}
}
