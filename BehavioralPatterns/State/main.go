package main

import "fmt"

type State interface {
	insertCoin(vm *VendingMachine)
	pressButton(vm *VendingMachine)
}

type VendingMachine struct {
	state State
}

func (v *VendingMachine) setState(s State) {
	v.state = s
}

func (v *VendingMachine) InsertCoin() {
	v.state.insertCoin(v)
}

func (v *VendingMachine) PressButton() {
	v.state.pressButton(v)
}

type NoCoinState struct{}

func (s *NoCoinState) insertCoin(vm *VendingMachine) {
	fmt.Println("Coin inserted")
	vm.setState(&HasCoinState{})
}

func (s *NoCoinState) pressButton(vm *VendingMachine) {
	fmt.Println("Insert coin first")
}

type HasCoinState struct{}

func (s *HasCoinState) insertCoin(vm *VendingMachine) {
	fmt.Println("Coin already inserted")
}

func (s *HasCoinState) pressButton(vm *VendingMachine) {
	fmt.Println("Dispensing item")
	vm.setState(&NoCoinState{})
}

func main() {

	vm := &VendingMachine{
		state: &NoCoinState{},
	}

	vm.PressButton()
	vm.InsertCoin()
	vm.InsertCoin()
	vm.PressButton()
}
