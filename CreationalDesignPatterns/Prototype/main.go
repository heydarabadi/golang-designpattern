package main

import (
	"fmt"
)

type Document interface {
	Clone() Document
	Print()
}

type Report struct {
	Title   string
	Content string
	Author  string
}

func (r *Report) Clone() Document {
	copy := *r
	return &copy
}

//func (r *Report) Clone() *Foo {
//	var clone Foo
//	data, _ := json.Marshal(r)
//	json.Unmarshal(data, &clone)
//	return &clone
//}

func (r *Report) Print() {
	fmt.Printf("Title: %s\nContent: %s\nAuthor: %s\n\n", r.Title, r.Content, r.Author)
}

func main() {
	baseReport := &Report{
		Title:   "Test",
		Content: "Test",
		Author:  "Test",
	}

	baseReport.Print()

	clone1 := baseReport.Clone().(*Report)
	clone1.Title = "Test2"
	clone1.Content = "Test2"
	clone1.Author = "Test2"
	clone1.Print()

	fmt.Printf("%v \r\n", &baseReport)
	fmt.Printf("%v \r\n", &clone1)

}
