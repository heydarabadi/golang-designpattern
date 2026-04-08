package main

import "fmt"

type Coffe interface {
	Cost() int
	Description() string
}

type SimpleCoffee struct{}

func (s *SimpleCoffee) Cost() int {
	return 5
}

func (s *SimpleCoffee) Description() string {
	return "Simple Coffee"
}

type CoffeeDecorator struct {
	coffee Coffe
}

type MilkDecorator struct {
	CoffeeDecorator
}

func (m *MilkDecorator) Cost() int {
	return m.coffee.Cost() + 2
}

func (m *MilkDecorator) Description() string {
	return "Milk Decorator" + " --- Milk"
}

type SugarDecorator struct {
	CoffeeDecorator
}

func (s *SugarDecorator) Cost() int {
	return s.coffee.Cost() + 5
}
func (s *SugarDecorator) Description() string {
	return "Sugar Decorator" + " --- Sugar"
}

func main() {
	coffee := &SimpleCoffee{}

	milkCoffee := &MilkDecorator{CoffeeDecorator{coffee}}

	suggarCoffee := &SugarDecorator{CoffeeDecorator{milkCoffee}}

	fmt.Printf("Description is %s\n", suggarCoffee.Description())
	fmt.Printf("Total Cost is %v \n\n", suggarCoffee.Cost())
}
