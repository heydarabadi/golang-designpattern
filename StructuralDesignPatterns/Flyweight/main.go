package main

import "fmt"

type TreeType struct {
	name  string
	color string
}

func (t *TreeType) Draw(x, y int) {
	fmt.Printf("%s %s %s\n", t.name, t.color, t.color)
}

type TreeFactory struct {
	treeType map[string]*TreeType
}

func NewTreeFactory() *TreeFactory {
	return &TreeFactory{make(map[string]*TreeType)}
}

func (tf *TreeFactory) RegisterAndGetTreeType(name, color string) *TreeType {
	key := name + "_" + color
	if tree, ok := tf.treeType[key]; ok {
		return tree
	}
	tree := &TreeType{name, color}
	tf.treeType[key] = tree
	return tree
}
func main() {

	factory := NewTreeFactory()

	tree1 := factory.RegisterAndGetTreeType("Oak", "Green")
	tree1.Draw(10, 20)

	tree2 := factory.RegisterAndGetTreeType("Oak", "Green")
	tree2.Draw(30, 40)

	tree3 := factory.RegisterAndGetTreeType("Pine", "DarkGreen")
	tree3.Draw(50, 60)

}
