package main

type Beverage interface {
	BoilWater()
	Brew()
	PourInCup()
	AddCondiments()
}

func PrepareDrink(b Beverage) {
	b.BoilWater()
	b.Brew()
	b.PourInCup()
	b.AddCondiments()

}

type Tea struct{}

func (t *Tea) BoilWater() {
	println("Boiling water")
}

func (t *Tea) Brew() {
	println("Steeping the tea")
}

func (t *Tea) PourInCup() {
	println("Pouring into cup")
}

func (t *Tea) AddCondiments() {
	println("Adding lemon")
}

type Coffee struct{}

func (c *Coffee) BoilWater() {
	println("Boiling water")
}

func (c *Coffee) Brew() {
	println("Dripping coffee through filter")
}

func (c *Coffee) PourInCup() {
	println("Pouring into cup")
}

func (c *Coffee) AddCondiments() {
	println("Adding sugar and milk")
}

func main() {
	tea := &Tea{}
	coffee := &Coffee{}

	PrepareDrink(tea)
	println("---")
	PrepareDrink(coffee)
}
