package main

import "fmt"

type Memento struct {
	state string
}

type Editor struct {
	content string
}

func (e *Editor) Write(text string) {
	e.content += text
}

func (e *Editor) Save() Memento {
	return Memento{state: e.content}
}

func (e *Editor) Restore(m Memento) {
	e.content = m.state
}

func (e *Editor) Print() {
	fmt.Println(e.content)
}

type History struct {
	mementos []Memento
}

func (h *History) Push(m Memento) {
	h.mementos = append(h.mementos, m)
}

func (h *History) Pop() Memento {
	last := h.mementos[len(h.mementos)-1]
	h.mementos = h.mementos[:len(h.mementos)-1]
	return last
}

func main() {

	editor := &Editor{}
	history := &History{}

	editor.Write("Hello ")
	history.Push(editor.Save())

	editor.Write("World")
	editor.Print()

	editor.Restore(history.Pop())
	editor.Print()
}
