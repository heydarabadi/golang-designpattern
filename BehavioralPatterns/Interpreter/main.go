package main

import "fmt"

type Expression interface {
	Interpret() int
}

type Number struct {
	value int
}

func (n Number) Interpret() int {
	return n.value
}

type Add struct {
	left  Expression
	right Expression
}

func (a *Add) Interpret() int {
	return a.left.Interpret() + a.right.Interpret()
}

func main() {
	five := Number{5}
	six := Number{6}

	expr := Add{five, &six}
	fmt.Println(expr.Interpret())
}
