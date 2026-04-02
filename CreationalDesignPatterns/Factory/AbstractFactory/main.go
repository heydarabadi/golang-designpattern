package main

// Button interface defines behavior for all button types
type Button interface {
	Render()
}

// Checkbox interface defines behavior for all checkbox types
type Checkbox interface {
	Render()
}

// LinuxButton is a concrete implementation of Button for Linux
type LinuxButton struct{}

// Render prints how a Linux button is rendered
func (LinuxButton) Render() {
	println("Render Linux Button")
}

// LinuxCheckBox is a concrete implementation of Checkbox for Linux
type LinuxCheckBox struct{}

// Render prints how a Linux checkbox is rendered
func (LinuxCheckBox) Render() {
	println("Render Linux Checkbox")
}

// WindowsButton is a concrete implementation of Button for Windows
type WindowsButton struct{}

// Render prints how a Windows button is rendered
func (WindowsButton) Render() {
	println("Render Windows Button")
}

// WindowsCheckbox is a concrete implementation of Checkbox for Windows
type WindowsCheckbox struct{}

// Render prints how a Windows checkbox is rendered
func (WindowsCheckbox) Render() {
	println("Render Windows Checkbox")
}

// MacButton is a concrete implementation of Button for Mac
type MacButton struct{}

// Render prints how a Mac button is rendered
func (MacButton) Render() {
	println("Render Mac Button")
}

// MacCheckbox is a concrete implementation of Checkbox for Mac
type MacCheckbox struct{}

// Render prints how a Mac checkbox is rendered
func (MacCheckbox) Render() {
	println("Render Mac Checkbox")
}

// GUIFactory defines an abstract factory interface
// for creating GUI components (Button and Checkbox)
type GUIFactory interface {
	CreateButton() Button
	CreateCheckbox() Checkbox
}

// WindowsFactory is a concrete factory that creates Windows UI components
type WindowsFactory struct{}

// CreateButton returns a WindowsButton
func (WindowsFactory) CreateButton() Button {
	return WindowsButton{}
}

// CreateCheckbox returns a WindowsCheckbox
func (WindowsFactory) CreateCheckbox() Checkbox {
	return WindowsCheckbox{}
}

// MacFactory is a concrete factory that creates Mac UI components
type MacFactory struct{}

// CreateButton returns a MacButton
func (MacFactory) CreateButton() Button {
	return MacButton{}
}

// CreateCheckbox returns a MacCheckbox
func (MacFactory) CreateCheckbox() Checkbox {
	return MacCheckbox{}
}

// LinuxFactory is a concrete factory that creates Mac UI components
type LinuxFactory struct{}

// CreateButton returns a LinuxButton
func (LinuxFactory) CreateButton() Button {
	return LinuxButton{}
}

// CreateCheckbox returns a MacCheckbox
func (LinuxFactory) CreateCheckbox() Checkbox {
	return LinuxCheckBox{}
}

func main() {

	// Declare factory variable using the abstract GUIFactory interface
	var factory GUIFactory

	// Assign WindowsFactory
	factory = WindowsFactory{}

	// Create Windows components
	button := factory.CreateButton()
	checkbox := factory.CreateCheckbox()

	// Render Windows components
	button.Render()
	checkbox.Render()

	// Switch factory to MacFactory
	factory = MacFactory{}

	// Create Mac components
	macButton := factory.CreateButton()
	macCheckBox := factory.CreateCheckbox()

	// Render Mac components
	macButton.Render()
	macCheckBox.Render()

	// Switch factory to LinuxFactory
	factory = LinuxFactory{}
	linuxButton := factory.CreateButton()
	linuxCheckBox := factory.CreateCheckbox()

	// Render Linux components
	linuxButton.Render()
	linuxCheckBox.Render()
}
