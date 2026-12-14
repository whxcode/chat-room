// Package app 统一协协调数据竞争
package router

import (
	"fmt"
	"strings"

	"chat-room/model"
)

type ExitPlayload struct {
	UserID string
}

type Router struct {
	users            *model.UserStorage
	message          chan model.MessgPlayload
	RegisterUserChan chan *model.User
}

func NewRouter() *Router {
	return &Router{
		users:            model.NewUserStorage(),
		message:          make(chan model.MessgPlayload, 100),
		RegisterUserChan: make(chan *model.User, 100),
	}
}

func (a *Router) Run() {
	for msg := range a.message {
		switch msg.Type {
		case model.UserJoin:
			user := model.NewUser(msg.UserID, msg.UserName)
			a.users.AddUser(user)
			a.RegisterUserChan <- user
		case model.UserLeave:
			a.users.RemoveUser(msg.UserID)
		case model.UserMessage:
			for _, user := range a.users.Users() {
				if msg.UserID == user.ID {
					continue
				}
				user.Send(msg)
			}
		}
	}
}

func (a *Router) PushUser(userID string, msg string) {
	a.message <- model.NewUserJonMessage(userID, userID, "")
	a.message <- model.NewUserMessage(userID, userID, msg)
}

func (a *Router) PushMsg(user *model.User, msg string) {
	if strings.HasPrefix(msg, "/") {
		fmt.Println("用户自身的请求；转发给用户处理")
		// command := register.Execute(msg)
		// msg := command.Excute()
		// a.message <- model.NewUserMessage(user.ID, user.Name, msg)
		return
	}

	a.message <- model.NewUserMessage(user.ID, user.Name, msg)
}

func (a *Router) Exit(user *model.User, msg string) {
	a.message <- model.NewUserLeaveMessage(user.ID, user.Name, msg)
	a.message <- model.NewUserMessage(user.ID, user.Name, msg)
}
