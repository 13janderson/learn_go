package main

import (
	"fmt"
)

// ex01
type IntegerFloat interface{ int | float64 }

func Double[N IntegerFloat](n N) N {
	return n + n
}

// ex02

// Type constrained interface. Can only be used withing Type constraints (i.e. generic parameters)
type Printable interface {
	fmt.Stringer
	~int | ~float64
}

type integer int

func (i integer) String() string {
	return fmt.Sprintf("%d", i)
}

type float float64

func (f float) String() string {
	return fmt.Sprintf("%f", f)
}

func Print[P Printable](p P) {
	fmt.Println(p.String())
}

// ex03
type LinkedList[T comparable] struct {
	head *Node[T]
}

type Node[T comparable] struct {
	val  T
	next *Node[T]
}

func NewLinkedList[T comparable]() LinkedList[T] {
	return LinkedList[T]{
		nil,
	}
}

func NewNode[T comparable](v T) *Node[T] {
	return &Node[T]{
		v,
		nil,
	}
}

func (l *LinkedList[T]) Add(v T) {

	node := NewNode(v)

	n := l.head

	if n == nil {
		l.head = node
	}

	for {
		if n.next == nil {
			n.next = node
			return
		}

		n = n.next
	}

	// if l.head == nil {
	// 	l.head = node
	// } else {
	// 	l.head.next= node
	// }
}

func (l *LinkedList[T]) Insert(v T, idx int) {
	// walk the list until we get to position i-1 and then set next
	// assume zero indexing
	n := l.head
	if n == nil {
		l.head = NewNode(v)
		return
	}

	for range idx - 1 {
		n = n.next
	}

	n.next = NewNode(v)
}

func (l *LinkedList[T]) Print() {
	n := l.head
	for {
		if n == nil {
			return
		}
		fmt.Print(n)
		n = n.next
	}
}

func (l *LinkedList[T]) Index(v T) int {

	n := l.head
	var idx int
	for {
		if n == nil {
			return -1
		}
		if n.val == v {
			return idx
		}
		n = n.next
		idx++
	}
}

func main() {
	fmt.Println(Double(2))
	fmt.Println(Double(2.64))

	Print(integer(2))
	Print(float(2.64))

	l := NewLinkedList[int]()
	l.Insert(10, 0)
	l.Insert(11, 1)
	l.Add(12)
	l.Add(13)
	fmt.Println(l.Index(10))
	fmt.Println(l.Index(11))
	fmt.Println(l.Index(12))
	fmt.Println(l.Index(13))
	l.Print()
}
