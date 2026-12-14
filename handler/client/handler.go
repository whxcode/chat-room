package client

import (
	"bufio"
	"log"
	"net"
	"strings"
	"time"

	imp "chat-room/interface"
	"chat-room/router"
)

type Client struct {
	router *router.Router
}

func reader(conn net.Conn) <-chan string {
	reader := bufio.NewReader(conn)
	receiverChain := make(chan string, 1)

	go func() {
		defer close(receiverChain)

		for {
			bLine, _, err := reader.ReadLine() // Read data from the connection
			if err != nil {
				return
			}

			line := string(bLine)
			receiverChain <- line
		}
	}()

	return receiverChain
}

var timeout_duration = time.Second * 4 // Set a timeout for the connectionout_exit

func (c *Client) Handler(conn net.Conn) {
	router := c.router
	reader := reader(conn)
	writer := bufio.NewWriter(conn)
	addr := conn.RemoteAddr().String()
	id := addr[strings.Index(addr, ":")+1:]
	defer conn.Close()

	router.PushUser(id, "加入了聊天室\n")
	user := <-router.RegisterUserChan
	timeout := time.NewTimer(timeout_duration) // Wait for the broadcast goroutine to start
	defer timeout.Stop()
	defer router.Exit(user, "离开了聊天室\n")
	defer log.Printf("User %s disconnected", user.ID)

	log.Printf("User %s connected", user.ID)

	for {
		select {
		case line, ok := <-reader:
			if !ok {
				return
			}

			if !timeout.Stop() {
				select {
				case <-timeout.C:
				default:
				}
			}

			router.PushMsg(user, line)

		case msg, ok := <-user.Msg:
			if !ok {
				return
			}

			conn.SetWriteDeadline(time.Now().Add(5 * time.Second)) // Set a write deadline to avoid blocking indefinitely
			_, err := writer.WriteString(msg)                      // Write message to the connection
			if err != nil {
				return
			}

			writer.Flush()
			// 写入之后继续记时
			// 响应完毕之后在重新计时
			timeout.Reset(timeout_duration) // Reset the timeout for each iteration
		case <-timeout.C:
			conn.Write([]byte("你已超时，退出聊天室\n"))
			return
		}
	}
}

var _ imp.Handler = (*Client)(nil)

func NewClient(r *router.Router) *Client {
	return &Client{
		router: r,
	}
}
