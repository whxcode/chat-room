package cmd

import (
	imp "chat-room/src/interface"
)

type WhoReply struct {
	// app *app.App
}

var _ imp.Reply = (*WhoReply)(nil)

func (w *WhoReply) Excute() string {
	return "Who hell"
}

type UnknownReply struct{}

var _ imp.Reply = (*UnknownReply)(nil)

func (w *UnknownReply) Excute() string {
	return "Unknown command"
}
