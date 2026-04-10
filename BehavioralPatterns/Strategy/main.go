package main

import "fmt"

type ShippingStrategy interface {
	Calculate(price float64) float64
}

type NormalShipping struct{}

func (n *NormalShipping) Calculate(price float64) float64 {
	return price + 10
}

type ExpressShipping struct{}

func (e *ExpressShipping) Calculate(price float64) float64 {
	return price + 25
}

type Pickup struct{}

func (p *Pickup) Calculate(price float64) float64 {
	return price

}

type Order struct {
	price    float64
	strategy ShippingStrategy
}

func (o *Order) SetStrategy(s ShippingStrategy) {
	o.strategy = s
}

func (o *Order) FinalPrice() float64 {
	return o.strategy.Calculate(o.price)
}

func main() {
	order := Order{price: 200}
	order.SetStrategy(&ExpressShipping{})
	fmt.Println(order.FinalPrice())

	order.SetStrategy(&Pickup{})
	fmt.Println(order.FinalPrice())

	order.SetStrategy(&NormalShipping{})
	fmt.Println(order.FinalPrice())
}
