package main

import "fmt"

type User struct {
	Name  string
	Age   int
	Email string
}

type UserBuilder struct {
	user User
}

func NewUserBuilder() *UserBuilder {
	return &UserBuilder{user: User{}}
}

func (ub *UserBuilder) WithName(name string) *UserBuilder {
	ub.user.Name = name
	return ub
}

func (ub *UserBuilder) WithAge(age int) *UserBuilder {
	ub.user.Age = age
	return ub
}

func (ub *UserBuilder) WithEmail(email string) *UserBuilder {
	ub.user.Email = email
	return ub
}

func (ub *UserBuilder) Build() User {
	return ub.user
}

func main() {
	user := NewUserBuilder().WithName("John").WithEmail("john@mail.com").WithAge(12).Build()
	fmt.Printf("%#v\n", user)
}
