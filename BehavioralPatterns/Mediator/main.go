package main

import "fmt"

type Mediator interface {
	SendMessage(msg string, user User)
}

type ChatRoom struct{}

func (c *ChatRoom) SendMessage(msg string, user User) {
	fmt.Printf("%s: %s\n", user.GetName(), msg)
}

type User interface {
	Send(msg string)
	GetName() string
}

type ChatUser struct {
	name     string
	mediator Mediator
}

func (u *ChatUser) Send(msg string) {
	u.mediator.SendMessage(msg, u)
}

func (u *ChatUser) GetName() string {
	return u.name
}

func main() {
	chat := &ChatRoom{}

	user1 := &ChatUser{name: "Ali", mediator: chat}
	user2 := &ChatUser{name: "Sara", mediator: chat}

	user1.Send("Hello")
	user2.Send("Hi Ali")
}
