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
	timeout := time.NewTimer(10 * time.Second) // Wait for the broadcast goroutine to start
	defer timeout.Stop()

	for {
		select {
		case line, ok := <-reader:
			if !ok {
				router.Exit(user, "主动退出了聊天室")
				return
			}

			// 应该是先暂停
			timeout.Reset(10 * time.Second) // Reset the timeout for each iteration

			go func() {
				for {
					// user.Ctx.

					time.Sleep(1 * time.Second)
					fmt.Println("模拟处理用户请求....:", line)
				}
			}()

			if !timeout.Stop() {
				select {
				case <-timeout.C:
				default:
				}
			}

			// router.PushMsg(user, line)

		case msg, ok := <-user.Msg:
			if !ok {
				return
			}

			conn.SetWriteDeadline(time.Now().Add(5 * time.Second)) // Set a write deadline to avoid blocking indefinitely
			_, err := writer.WriteString(msg)                      // Write message to the connection
			if err != nil {
				fmt.Println("Error writing to connection:", err)
				router.Exit(user, "写入消息失败，退出聊天室")
				return
			}

			writer.Flush()
		// 写入之后继续记时
		case <-timeout.C:
			fmt.Println("超时退出了")
			router.Exit(user, "超时退出了聊天室")
			return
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
