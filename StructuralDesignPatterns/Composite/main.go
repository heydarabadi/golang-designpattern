package main

import "fmt"

// Employee is the Component interface in the Composite pattern.
// Both Leaf (Developer) and Composite (Manager) must implement this interface.
type Employee interface {
	Show()
}

// Developer is a Leaf node.
// Leaf objects do not contain other employees.
type Developer struct {
	name string
}

// Show prints the developer's information.
func (developer *Developer) Show() {
	fmt.Println("Developer", developer.name)
}

// manager is the Composite node.
// A manager can contain multiple employees (developers or other managers).
type manager struct {
	name         string
	subordinates []Employee // holds child components
}

// Add adds a new employee under the manager.
func (manager *manager) Add(emp Employee) {
	manager.subordinates = append(manager.subordinates, emp)
}

// Show prints the manager and recursively calls Show on all subordinates.
func (manager *manager) Show() {
	fmt.Println("Manager", manager.name)

	// Iterate through all subordinates and call Show()
	for _, emp := range manager.subordinates {
		emp.Show()
	}
}

func main() {

	// Create developer leaf nodes
	dev1 := &Developer{"Ali"}
	dev2 := &Developer{"Sara"}
	dev3 := &Developer{"Reza"}

	// Create managers (composite nodes)
	manager1 := &manager{name: "Ahmad"}
	manager2 := &manager{name: "Mohammad"}

	// Add developers to managers
	manager1.Add(dev1)
	manager1.Add(dev2)

	manager2.Add(dev3)

	// Create top-level manager (CEO)
	boss := &manager{name: "CEO"}

	// Add managers under CEO
	boss.Add(manager1)
	boss.Add(manager2)

	// Display the whole organization structure
	// This triggers recursive calls through the composite tree
	boss.Show()
}
