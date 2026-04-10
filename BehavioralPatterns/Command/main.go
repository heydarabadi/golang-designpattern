package main

import "fmt"

type Light struct {
	isOn bool
}

func (l *Light) On() {
	l.isOn = true
	fmt.Println("On")
}
func (l *Light) Off() {
	l.isOn = false
	fmt.Println("Off")
}

func (command *TurnOnCommand) Undo() {
	command.light.Off()
}

func (command *TurnOffCommand) Undo() {
	command.light.On()
}

type Command interface {
	Execute()
	Undo()
}

type TurnOnCommand struct {
	light *Light
}

func (command *TurnOnCommand) Execute() {
	command.light.On()
}

type TurnOffCommand struct {
	light *Light
}

func (command *TurnOffCommand) Execute() {
	command.light.Off()
}

type Remote struct {
	undoStack []Command
	redoStack []Command
}

func (r *Remote) Press(cmd Command) {
	cmd.Execute()
	r.undoStack = append(r.undoStack, cmd)
	r.redoStack = nil
}

func (r *Remote) Undo() {
	if len(r.undoStack) == 0 {
		fmt.Println("Nothing to undo")
		return
	}

	cmd := r.undoStack[len(r.undoStack)-1]
	r.undoStack = r.undoStack[:len(r.undoStack)-1]

	cmd.Undo()
	r.redoStack = append(r.redoStack, cmd)
}

func (r *Remote) Redo() {
	if len(r.redoStack) == 0 {
		fmt.Println("Nothing to redo")
		return
	}

	cmd := r.redoStack[len(r.redoStack)-1]
	r.redoStack = r.redoStack[:len(r.redoStack)-1]

	cmd.Execute()
	r.undoStack = append(r.undoStack, cmd)
}
func main() {
	light := &Light{}
	remote := &Remote{}

	onCmd := &TurnOnCommand{light}
	offCmd := &TurnOffCommand{light}

	remote.Press(onCmd)  // Light is ON
	remote.Press(offCmd) // Light is OFF

	remote.Undo() // Undo OFF → turns ON
	remote.Undo() // Undo ON → turns OFF
	remote.Undo() // Nothing to undo

	remote.Redo() // Redo ON
	remote.Redo() // Redo OFF
	remote.Redo() // Nothing to redo
}
