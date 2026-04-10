package main

import "fmt"

type Iterator interface {
	HasNext() bool
	Next() string
}

type UserCollection struct {
	users []string
}

type UserIterator struct {
	users []string
	index int
}

func (it *UserIterator) HasNext() bool {
	return it.index < len(it.users)
}

func (it *UserIterator) Next() string {
	if it.HasNext() {
		user := it.users[it.index]
		it.index++
		return user
	}
	return ""
}

func (c *UserCollection) Iterator() Iterator {
	return &UserIterator{
		users: c.users,
		index: 0,
	}
}

func main() {
	users := &UserCollection{
		users: []string{"John", "Smith", "Jack"},
	}
	it := users.Iterator()
	for it.HasNext() {
		fmt.Println(it.Next())
	}
}
