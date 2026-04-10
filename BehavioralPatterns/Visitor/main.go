package main

type Visitor interface {
	VisitFile(f *File)
	VisitFolder(f *Folder)
}
type Node interface {
	Accept(v Visitor)
}
type File struct {
	name string
	size int
}

func (f *File) Accept(v Visitor) {
	v.VisitFile(f)
}

type Folder struct {
	name  string
	nodes []Node
}

func (f *Folder) Accept(v Visitor) {
	v.VisitFolder(f)

	for _, n := range f.nodes {
		n.Accept(v)
	}
}

type SizeVisitor struct {
	total int
}

func (s *SizeVisitor) VisitFile(f *File) {
	s.total += f.size
}

func (s *SizeVisitor) VisitFolder(f *Folder) {
	// folder size calculation if needed
}
func main() {

	file1 := &File{"a.txt", 100}
	file2 := &File{"b.txt", 200}

	folder := &Folder{
		name:  "docs",
		nodes: []Node{file1, file2},
	}

	visitor := &SizeVisitor{}

	folder.Accept(visitor)

	println("Total size:", visitor.total)
}
