package server

import (
	"net"

	imp "chat-room/interface"
	"chat-room/router"
)

type Server struct {
	listener net.Listener
	router   *router.Router
	handler  imp.Handler
}

func (s *Server) accept() <-chan net.Conn {
	result := make(chan net.Conn, 10)

	go func() {
		for {
			conn, err := s.listener.Accept()
			if err != nil {
				close(result)
				return
			}

			result <- conn
		}
	}()

	return result
}

func NewServer(addr string, r *router.Router, handler imp.Handler) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		panic(err)
	}

	defer listener.Close()

	s := &Server{
		listener: listener,
		router:   r,
	}

	go s.router.Run()

	conns := s.accept()

	for conn := range conns {
		go handler.Handler(conn)
	}
}
