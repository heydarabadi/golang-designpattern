package main

import "fmt"

type PaymentProcessor interface {
	Pay(amount float64)
}

type Shaparak struct{}

func (stripe *Shaparak) MakePayment(amount float64) {
	fmt.Println("Shaparak payment:", amount)
}

type ShaparakAdapter struct {
	stripe *Shaparak
}

func (stripe *ShaparakAdapter) Pay(amount float64) {
	stripe.stripe.MakePayment(amount)
}

func main() {
	stripe := &Shaparak{}
	adapter := &ShaparakAdapter{stripe}

	var payment PaymentProcessor = adapter

	payment.Pay(100)
}
