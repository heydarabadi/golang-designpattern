package main

import "fmt"

// ======================
// Interface
// ======================
type Payment interface {
	Pay(amount float64)
}

// ======================
// Payment Types
// ======================
type CreditCard struct{}

func (c CreditCard) Pay(amount float64) {
	fmt.Println("Paid", amount, "with Credit Card")
}

type PayPal struct{}

func (p PayPal) Pay(amount float64) {
	fmt.Println("Paid", amount, "with PayPal")
}

type ZarinPal struct{}

func (z ZarinPal) Pay(amount float64) {
	fmt.Println("Paid", amount, "with ZarinPal")
}

// ======================
// Registry Factory
// ======================
var factories = make(map[string]func() Payment)

func Register(name string, factory func() Payment) {
	factories[name] = factory
}

func CreatePayment(name string) Payment {
	if factory, ok := factories[name]; ok {
		return factory()
	}
	return nil
}

// ======================
// Auto Register (init)
// ======================
func init() {
	Register("creditcard", func() Payment {
		return CreditCard{}
	})

	Register("paypal", func() Payment {
		return PayPal{}
	})

	Register("zarinpal", func() Payment {
		return ZarinPal{}
	})
}

// ======================
// Main
// ======================
func main() {
	payment := CreatePayment("creditcard")
	payment.Pay(2000)

	payment = CreatePayment("paypal")
	payment.Pay(4000)

	payment = CreatePayment("zarinpal")
	payment.Pay(50000)
}
