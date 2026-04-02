package main

import "fmt"

// Define Interfaces
type Payment interface {
	Pay(amount float64)
}
type PaymentFactory interface {
	CreatePayment() Payment
}

// Define Types
type CreditCard struct{}

// Add the Pay method for CreditCard
func (c CreditCard) Pay(amount float64) {
	fmt.Printf("Paid %.2f with Credit Card\n", amount)
}

type PayPal struct{}

// Add the Pay method for PayPal
func (p PayPal) Pay(amount float64) {
	fmt.Printf("Paid %.2f with PayPal\n", amount)
}

// Define Factories
type CreditCardFactory struct{}

func (c CreditCardFactory) CreatePayment() Payment {
	return CreditCard{}
}

type PayPalFactory struct{}

func (p PayPalFactory) CreatePayment() Payment {
	return PayPal{} // یا return &PayPal{}
}

func main() {

	var factory PaymentFactory
	factory = CreditCardFactory{}
	payment := factory.CreatePayment()
	payment.Pay(2000)

	factory = PayPalFactory{}
	payment = factory.CreatePayment()
	payment.Pay(4000)
}
