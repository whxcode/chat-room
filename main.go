package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"chat-room/src"
)

var message = make(chan playload, 10)

type playload struct {
	UserID   string
	UserName string
	Msg      string
}

func reader(conn net.Conn) <-chan string {
	reader := bufio.NewReader(conn)
	result := make(chan string, 1)

	go func() {
		defer close(result)
		for {
			bLine, _, err := reader.ReadLine() // Read data from the connection
			if err != nil {
				fmt.Println("Error reading from connection:", err)
				return
			}

			line := string(bLine)
			result <- line
		}
	}()

	return result
}

func handleConnection(conn net.Conn) {
	reader := reader(conn)
	writer := bufio.NewWriter(conn)
	addr := conn.RemoteAddr().String()
	id := addr[strings.Index(addr, ":")+1:]
	user := src.AddUser(id)
	quit := make(chan struct{}) // Channel to signal when the user exits

	// src.User[]

	message <- playload{
		UserID:   user.ID,
		UserName: user.Name,
		Msg:      "加入了聊天室",
	}

	go exit(conn, quit, user)

	for {
		select {
		case line, ok := <-reader:
			if !ok {
				message <- playload{
					UserID:   user.ID,
					UserName: user.Name,
					Msg:      "退出了聊天室",
				}

				fmt.Println("用户已退出")
				quit <- struct{}{} // Signal that the user has exited

				return
			}

			message <- playload{
				UserID:   user.ID,
				UserName: user.Name,
				Msg:      line,
			}

		case msg, ok := <-src.GetUser(id).Msg:
			if !ok {
				fmt.Println("用户已退出")
				return
			}

			conn.SetWriteDeadline(time.Now().Add(5 * time.Second)) // Set a write deadline to avoid blocking indefinitely

			_, err := writer.WriteString(msg) // Write message to the connection
			if err != nil {
				fmt.Println("Error writing to connection:", err)
			}
			writer.Flush()

			// 当前客户端退出
		}
	}
}

func broadcast() {
	for msg := range message {
		for _, user := range src.Users() {
			if msg.UserID == user.ID {
				continue
			}

			user.Msg <- "[" + msg.UserName + "]:" + msg.Msg + "\n"
		}
	}
}

func AcceptConnections(listener net.Listener) <-chan net.Conn {
	result := make(chan net.Conn, 10)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			close(result)
			return
		}

		result <- conn
	}()

	return result
}

func exit(conn net.Conn, quit <-chan struct{}, user *src.User) {
	for {
		select {
		case <-quit:
			fmt.Println("Connection closed 主动:", conn.RemoteAddr().String())
			conn.Close()
			src.RemoveUser(user.ID)
			return
			// User is still active, continue waiting
		case <-time.After(5 * time.Second):
			conn.SetReadDeadline(time.Now().Add(5 * time.Second)) // Set a read deadline to avoid blocking indefinitely
			conn.Write([]byte("Have you online?"))                // Send a heartbeat to check if the connection is still active

			fmt.Println("Connection closed: 被动", conn.RemoteAddr().String())
			conn.Close()
			src.RemoveUser(user.ID)
			return
		}
	}
}

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error starting server:", err)
	}

	defer listener.Close()
	go broadcast()

	timeout := time.NewTicker(time.Minute) // Wait for the broadcast goroutine to startNe
	defer timeout.Stop()

	for {
		select {
		case conn, ok := <-AcceptConnections(listener):
			if !ok {
				fmt.Println("Error accepting connection")
				return
			}

			go handleConnection(conn)

		case <-timeout.C:
			fmt.Println("Server is running on port 8080...")
		}
	}
}
