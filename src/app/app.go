// Package app 统一协协调数据竞争
package app

import (
	"strings"

	"chat-room/src"
	"chat-room/src/handler/register"
	"chat-room/src/model"
)

type ExitPlayload struct {
	UserID string
}

type App struct {
	users            *src.UserStorage
	message          chan model.MessgPlayload
	registerUserChan chan *src.User
}

func NewApp() *App {
	return &App{
		users:            src.NewUserStorage(),
		message:          make(chan model.MessgPlayload, 100),
		registerUserChan: make(chan *src.User, 100),
	}
}

func (a *App) Run() {
	for msg := range a.message {
		switch msg.Type {
		case model.UserJoin:
			a.users.AddUser(src.NewUser(msg.UserID, msg.UserName))
		case model.UserLeave:
			a.users.RemoveUser(msg.UserID)
		case model.UserMessage:
			for _, user := range a.users.Users() {
				if msg.UserID == user.ID {
					continue
				}
			}

		}
	}
}

func (a *App) PushUser(user *src.User) {
	a.registerUserChan <- user
	a.PushMsg(user, "加入了聊天室")
}

func (a *App) PushMsg(user *src.User, msg string) {
	if strings.HasPrefix(msg, "/") {
		command := register.Execute(msg)
		msg := command.Excute()
		a.message <- model.NewUserMessage(user.ID, user.Name, msg)
		return
	}

	a.message <- model.NewUserMessage(user.ID, user.Name, msg)
}

func (a *App) Exit(user *src.User, msg string) {
	a.message <- model.NewUserLeaveMessage(user.ID, user.Name, msg)

	a.PushMsg(user, msg)
}
