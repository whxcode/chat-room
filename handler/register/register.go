package register

import (
	"fmt"

	cmd "chat-room/src/handler/command"
	imp "chat-room/src/interface"
)

func who() {
	fmt.Println("call who")
}

func Execute(command string) imp.Reply {
	switch command {
	case "/who":
		return &cmd.WhoReply{}
	default:
		return &cmd.UnknownReply{}
	}
}
