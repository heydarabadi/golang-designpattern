package main

import (
	"fmt"
	"strings"
)

type Notification interface {
	Send(message string)
}

type Email struct{}

type Sms struct{}

func (e Sms) Send(message string) {
	fmt.Println("Sms Delivered" + "Content Is " + message)
}

func (e Email) Send(message string) {
	fmt.Println("Email Delivered" + "Content Is " + message)
}

func NotificationFactory(notificationType string) Notification {
	switch strings.ToLower(notificationType) {
	case "email":
		return new(Email)
	case "sms":
		return new(Sms)
	}

	return nil
}

func main() {
	notifier := NotificationFactory("sms")
	notifier.Send("Hello World")
}
