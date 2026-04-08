package main

import "fmt"

type MessageService interface {
	Send(message string)
}

type BasicMessageService struct{}

func (b *BasicMessageService) Send(message string) {
	fmt.Println("sending message", message)
}

type MessageDecorator struct {
	service MessageService
}

type LoggingDecorator struct {
	MessageDecorator
}

func (l *LoggingDecorator) Send(message string) {
	fmt.Println("[LOG] About to send:", message)
	l.service.Send(message)
	fmt.Println("[LOG] Sent:", message)
}

type CounterDecorator struct {
	MessageDecorator
	counter int
}

type TestDecorator struct {
	MessageDecorator
}

func (t *TestDecorator) Send(message string) {
	fmt.Println("[TEST] About to send:", message)
	t.service.Send(message)
}

func (c *CounterDecorator) Send(message string) {
	c.counter++
	fmt.Println("sending message", c.counter, message)
	c.service.Send(message)
}

func main() {
	service := &BasicMessageService{}

	logged := &LoggingDecorator{MessageDecorator{service: service}}
	countedLogged := &CounterDecorator{MessageDecorator{logged}, 0}
	test := &TestDecorator{MessageDecorator{countedLogged}}

	test.Send("Hello World")
	fmt.Println("----")
	test.Send("Another message")
}
