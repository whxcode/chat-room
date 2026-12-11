// Package app 统一协协调数据竞争
package app

import (
	"fmt"
	"strings"

	"chat-room/src"
	"chat-room/src/handler/register"
	"chat-room/src/model"
)

type ExitPlayload struct {
	UserID string
}

type App struct {
	users *src.UserStorage

	message          chan model.MessgPlayload
	quits            chan ExitPlayload
	registerUserChan chan *src.User
}

func NewApp() *App {
	return &App{
		users:            src.NewUserStorage(),
		message:          make(chan model.MessgPlayload, 100),
		quits:            make(chan ExitPlayload, 100),
		registerUserChan: make(chan *src.User, 100),
	}
}

func (a *App) Run() {
	for {
		select {
		case playload, ok := <-a.quits:
			{

				if !ok {
					fmt.Println("quits channel closed")
				}

				a.users.RemoveUser(playload.UserID)

			}
		case user, ok := <-a.registerUserChan:
			{
				if !ok {
					fmt.Println("registerUserChan channel closed")
				}

				a.users.AddUser(user)
			}
		case msg, ok := <-a.message:
			{

				if !ok {
					fmt.Println("Message channel closed")
					return
				}

				for _, user := range a.users.Users() {
					if msg.UserID == user.ID {
						continue
					}

					// TODO::
					// 确保某个用户阻塞时;不影响整体.
					// 但是这儿如果会不会丢失消息呢? 这儿可以考虑使用缓冲区,或者使用一个队列来存储消息,然后再去发送
					select {
					case user.Msg <- "[" + msg.UserName + "]:" + msg.Msg + "\n":
					default:
					}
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
		a.message <- model.NewMessgPlayload(user.ID, user.Name, msg)
		return
	}

	a.message <- model.NewMessgPlayload(user.ID, user.Name, msg)
}

func (a *App) Exit(user *src.User, msg string) {
	a.quits <- ExitPlayload{UserID: user.ID} // Signal that the user has exited

	a.PushMsg(user, msg)
}
