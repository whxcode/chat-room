package model

import (
	"context"
)

type User struct {
	Ctx    context.Context
	cancel context.CancelFunc
	ID     string
	Name   string
	Msg    chan string
}

func NewUser(id, name string) *User {
	ctx, cancel := context.WithCancel(context.Background())
	return &User{
		Ctx:    ctx,
		cancel: cancel,
		ID:     id,
		Name:   name,
		Msg:    make(chan string),
	}
}

func (u *User) Send(msg MessgPlayload) {
	u.Msg <- "[" + msg.UserName + "]: " + msg.Msg + "\n"
}

type UserStorage (map[string]*User)

func NewUserStorage() *UserStorage {
	u := make(UserStorage)
	return &u
}

func (u *UserStorage) AddUser(user *User) *User {
	if _, exists := (*u)[user.ID]; exists {
		return nil // User already exists
	}

	(*u)[user.ID] = user
	return user
}

func (u *UserStorage) GetUser(id string) *User {
	if user, exists := (*u)[id]; exists {
		return user
	}

	return nil // User not found
}

func (u *UserStorage) RemoveUser(id string) {
	if _, exists := (*u)[id]; !exists {
		return // User does not exist
	}

	(*u)[id].cancel()
	close((*u)[id].Msg) // Close the message channel for the user
	delete((*u), id)
}

func (u *UserStorage) Users() UserStorage {
	return *u
}
