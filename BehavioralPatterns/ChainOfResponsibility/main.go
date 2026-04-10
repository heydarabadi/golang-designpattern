package main

import "fmt"

type Handler interface {
	SetNext(handler Handler)
	Handle(request string)
}

type BaseHandler struct {
	next Handler
}

func (bh *BaseHandler) SetNext(handler Handler) {
	bh.next = handler
}

func (bh *BaseHandler) CallNext(request string) {
	if bh.next != nil {
		bh.next.Handle(request)
	}
}

type AuthHandler struct {
	BaseHandler
}

func (ah *AuthHandler) Handle(request string) {
	if request != "valid_username" {
		fmt.Println("Authentication Failed")
		return
	}
	fmt.Println("Authentication Success")
	ah.CallNext(request)
}

type LoggingHandler struct {
	BaseHandler
}

func (alh *LoggingHandler) Handle(request string) {
	fmt.Println("Logging Request: " + request)
	alh.CallNext(request)
}

type BusinessHandler struct {
	BaseHandler
}

func (bh *BusinessHandler) Handle(request string) {
	fmt.Println("Business Request: " + request)
}

type BlockUserHandler struct {
	BaseHandler
}

func (bh *BlockUserHandler) Handle(request string) {
	if request == "test" {
		fmt.Println("Block User Test")
		return
	}
	fmt.Println("User Is Not Blocked: " + request)
	bh.CallNext(request)
}

func main() {
	logging := &LoggingHandler{}
	blockUser := &BlockUserHandler{}
	auth := &AuthHandler{}
	business := &BusinessHandler{}

	logging.SetNext(blockUser)
	blockUser.SetNext(auth)
	auth.SetNext(business)

	logging.Handle("test")
}
