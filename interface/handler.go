package imp

import "net"

type Handler interface {
	Handler(conn net.Conn)
}
