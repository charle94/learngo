package linkedlist

import "fmt"

// List is a singly linked list. Indexing is 0-based.
type List[T any] struct {
	head *node[T]
	len  int
}

type node[T any] struct {
	value T
	next  *node[T]
}

func New[T any]() *List[T] {
	return &List[T]{}
}

func (l *List[T]) Len() int {
	return l.len
}

func (l *List[T]) PushFront(v T) {
	l.head = &node[T]{value: v, next: l.head}
	l.len++
}

func (l *List[T]) PushBack(v T) {
	n := &node[T]{value: v}
	if l.head == nil {
		l.head = n
		l.len++
		return
	}
	cur := l.head
	for cur.next != nil {
		cur = cur.next
	}
	cur.next = n
	l.len++
}

func (l *List[T]) Get(i int) (T, bool) {
	var zero T
	n := l.nodeAt(i)
	if n == nil {
		return zero, false
	}
	return n.value, true
}

// Insert places v at index i, shifting later elements right.
// i may equal Len(), which appends.
func (l *List[T]) Insert(i int, v T) bool {
	if i < 0 || i > l.len {
		return false
	}
	if i == 0 {
		l.PushFront(v)
		return true
	}
	prev := l.nodeAt(i - 1)
	prev.next = &node[T]{value: v, next: prev.next}
	l.len++
	return true
}

func (l *List[T]) Delete(i int) bool {
	if i < 0 || i >= l.len {
		return false
	}
	if i == 0 {
		l.head = l.head.next
		l.len--
		return true
	}
	prev := l.nodeAt(i - 1)
	prev.next = prev.next.next
	l.len--
	return true
}

func (l *List[T]) Values() []T {
	out := make([]T, 0, l.len)
	for n := l.head; n != nil; n = n.next {
		out = append(out, n.value)
	}
	return out
}

func (l *List[T]) String() string {
	return fmt.Sprint(l.Values())
}

func (l *List[T]) nodeAt(i int) *node[T] {
	if i < 0 || i >= l.len {
		return nil
	}
	n := l.head
	for j := 0; j < i; j++ {
		n = n.next
	}
	return n
}
