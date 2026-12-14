package main

import (
	"chat-room/handler/client"
	router "chat-room/router"
	"chat-room/server"
)

func main() {
	router := router.NewRouter()
	server.NewServer(":8080", router, client.NewClient(router))
}
