package main

import "fmt"

type Observer interface {
	Update(news string)
}

type NewsSubscriber struct {
	name string
}

func (n *NewsSubscriber) Update(news string) {
	fmt.Printf("%s received news: %s\n", n.name, news)
}

type NewsAgency struct {
	observers []Observer
}

func (n *NewsAgency) Subscribe(o Observer) {
	n.observers = append(n.observers, o)
}

func (n *NewsAgency) Notify(news string) {
	for _, observer := range n.observers {
		observer.Update(news)
	}
}

func main() {

	agency := &NewsAgency{}

	user1 := &NewsSubscriber{name: "Ali"}
	user2 := &NewsSubscriber{name: "Sara"}

	agency.Subscribe(user1)
	agency.Subscribe(user2)

	agency.Notify("New Go version released!")
}
