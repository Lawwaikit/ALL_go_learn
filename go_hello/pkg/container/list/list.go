package list

import (
	"fmt"
	"strings"
)

// Node 双向链表节点
type Node[T any] struct {
	Value T
	Prev  *Node[T]
	Next  *Node[T]
}

func (d *Node[T]) String() string {
	return fmt.Sprintf("%+v", d.Value)
}

// DoublyLinkedList 双向链表
type DoublyLinkedList[T any] struct {
	head *Node[T] // dummy head
	tail *Node[T] // dummy tail
	size int
}

func (d *DoublyLinkedList[T]) String() string {
	var sb strings.Builder
	sb.WriteString("[")
	for curr := d.head.Next; curr != nil && curr != d.tail; curr = curr.Next {
		sb.WriteString(fmt.Sprintf("%s", curr))
		if curr.Next != d.tail {
			sb.WriteString(" -> ")
		}
	}
	sb.WriteString(fmt.Sprintf("] size:%d", d.size))
	return sb.String()
}

func NewDoublyLinkedList[T any]() *DoublyLinkedList[T] {
	// 创建dummy head和dummy tail并相连
	head, tail := &Node[T]{}, &Node[T]{}
	head.Next, tail.Prev = tail, head
	return &DoublyLinkedList[T]{
		head: head,
		tail: tail,
		size: 0,
	}
}

// Size returns the number of elements of list d
func (d *DoublyLinkedList[T]) Size() int {
	return d.size
}

// Front returns the first element of list l or nil if the list is empty.
func (d *DoublyLinkedList[T]) Front() *Node[T] {
	if d.size == 0 {
		return nil
	}
	return d.head.Next
}

// Back returns the last element of list l or nil if the list is empty.
func (d *DoublyLinkedList[T]) Back() *Node[T] {
	if d.size == 0 {
		return nil
	}
	return d.tail.Prev
}

// Remove removes e from l if e is an element of list l.
// It returns the element value e.Value.
// The element must not be nil.
func (d *DoublyLinkedList[T]) Remove(node *Node[T]) bool {
	node.Prev.Next = node.Next
	node.Next.Prev = node.Prev
	node.Prev = nil
	node.Next = nil
	d.size--
	return true
}

// PushFront inserts a new element e with value v at the front of list l and returns e.
func (d *DoublyLinkedList[T]) PushFront(value T) *Node[T] {
	node := &Node[T]{Value: value}
	first := d.head.Next
	node.Next, first.Prev = first, node
	d.head.Next, node.Prev = node, d.head
	d.size++
	return node
}

// PushBack inserts a new element e with value v at the back of list l and returns e.
func (d *DoublyLinkedList[T]) PushBack(value T) *Node[T] {
	node := &Node[T]{Value: value}
	last := d.tail.Prev
	node.Prev, last.Next = last, d.tail
	d.tail.Prev, node.Next = node, d.tail
	d.size++
	return node
}

// RemoveFront
func (d *DoublyLinkedList[T]) RemoveFront() *Node[T] {
	if d.size == 0 {
		return nil
	}
	node := d.Front()
	d.Remove(node)
	return node
}

// RemoveBack
func (d *DoublyLinkedList[T]) RemoveBack() *Node[T] {
	if d.size == 0 {
		return nil
	}
	node := d.Back()
	d.Remove(node)
	return node
}

// MoveToFront moves element e to the front of list l.
// If e is not an element of l, the list is not modified.
// The element must not be nil.
func (d *DoublyLinkedList[T]) MoveToFront(node *Node[T]) {
	node.Prev.Next, node.Next.Prev = node.Next, node.Prev
	first := d.head.Next
	node.Next, first.Prev = first, node
	d.head.Next, node.Prev = node, d.head
}

// MoveToBack moves element e to the back of list l.
// If e is not an element of l, the list is not modified.
// The element must not be nil.
func (d *DoublyLinkedList[T]) MoveToBack(node *Node[T]) {
	node.Prev.Next, node.Next.Prev = node.Next, node.Prev
	last := d.tail.Prev
	node.Prev, last.Next = last, d.tail
	d.tail.Prev, node.Next = node, d.tail
}

func (d *DoublyLinkedList[T]) DebugPrint() {
	fmt.Printf("List Debug:[")
	for curr := d.head; curr != nil; curr = curr.Next {
		if curr == d.head {
			fmt.Printf("<head> -> ")
		} else if curr == d.tail {
			fmt.Printf("<tail>")
		} else {
			fmt.Printf("%v -> ", curr.Value)
			if curr == curr.Next {
				fmt.Printf("发生死循环")
				panic("发生死循环")
			}
		}
	}
	fmt.Printf("] || [")
	for curr := d.tail; curr != nil; curr = curr.Prev {
		if curr == d.head {
			fmt.Printf("<head>")
		} else if curr == d.tail {
			fmt.Printf("<tail> -> ")
		} else {
			fmt.Printf("%v -> ", curr.Value)
			if curr == curr.Prev {
				fmt.Printf("发生死循环")
				panic("发生死循环")
			}
		}
	}
	fmt.Printf("]\n")
}
