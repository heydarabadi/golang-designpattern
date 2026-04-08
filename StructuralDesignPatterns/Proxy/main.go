package main

import "fmt"

type Service interface {
	Request(user string)
}

type RealService struct{}

func (r *RealService) Request(user string) {
	fmt.Printf("✅ Request processed for user: %s\n", user)
}

type ServiceProxy struct {
	RealService  *RealService
	allowedUsers map[string]bool
}

func NewServiceProxy() *ServiceProxy {
	return &ServiceProxy{RealService: &RealService{}, allowedUsers: map[string]bool{
		"root":    true,
		"manager": true,
	}}
}

func (p *ServiceProxy) Request(user string) {
	if p.allowedUsers[user] {
		fmt.Println("🔐 Access granted")
		p.RealService.Request(user)
	} else {
		fmt.Println("⛔ Access denied for user:", user)
	}
}

func main() {
	proxy := NewServiceProxy()
	proxy.Request("root")
	proxy.Request("manager")
	proxy.Request("john")
	proxy.Request("Cris")
}
