package client

import (
	"net"

	imp "chat-room/interface"
)

type Client struct{}

// Handler implements [imp.Handler].
func (c *Client) Handler(conn net.Conn) {
}

var _ imp.Handler = (*Client)(nil)
