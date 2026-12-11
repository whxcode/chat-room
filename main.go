package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"chat-room/src"
	"chat-room/src/app"
)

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

func handleConnection(router *app.App, conn net.Conn) {
	reader := reader(conn)
	writer := bufio.NewWriter(conn)
	addr := conn.RemoteAddr().String()
	id := addr[strings.Index(addr, ":")+1:]
	user := src.NewUser(id, id)
	defer conn.Close()

	router.PushUser(user)

	for {
		select {
		case line, ok := <-reader:
			if !ok {
				router.Exit(user)
				return
			}

			// command 一般都是作用自己的业务;不用广播出去

			router.PushMsg(user, line)

		case msg, ok := <-user.Msg:
			if !ok {
				return
			}

			conn.SetWriteDeadline(time.Now().Add(5 * time.Second)) // Set a write deadline to avoid blocking indefinitely
			_, err := writer.WriteString(msg)                      // Write message to the connection
			if err != nil {
				fmt.Println("Error writing to connection:", err)
			}

			writer.Flush()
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

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error starting server:", err)
	}

	router := app.NewApp()

	defer listener.Close()
	go router.Run()

	timeout := time.NewTicker(time.Minute) // Wait for the broadcast goroutine to startNe
	defer timeout.Stop()

	for {
		select {
		case conn, ok := <-AcceptConnections(listener):
			if !ok {
				fmt.Println("Error accepting connection")
				return
			}

			go handleConnection(router, conn)

		case <-timeout.C:
			fmt.Println("Server is running on port 8080...")
		}
	}
}
