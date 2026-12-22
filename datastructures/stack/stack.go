package stack

const defaultCapacity = 10

// Array is a fixed-capacity stack backed by a slice.
type Array[T any] struct {
	data []T
	cap  int
}

func NewArray[T any](capacity int) *Array[T] {
	if capacity <= 0 {
		capacity = defaultCapacity
	}
	return &Array[T]{data: make([]T, 0, capacity), cap: capacity}
}

func (s *Array[T]) Len() int { return len(s.data) }

func (s *Array[T]) Push(v T) bool {
	if len(s.data) == s.cap {
		return false
	}
	s.data = append(s.data, v)
	return true
}

func (s *Array[T]) Pop() (T, bool) {
	var zero T
	if len(s.data) == 0 {
		return zero, false
	}
	i := len(s.data) - 1
	v := s.data[i]
	s.data[i] = zero
	s.data = s.data[:i]
	return v, true
}

func (s *Array[T]) Peek() (T, bool) {
	var zero T
	if len(s.data) == 0 {
		return zero, false
	}
	return s.data[len(s.data)-1], true
}

// Linked is an unbounded stack backed by a linked list.
type Linked[T any] struct {
	top *linkedNode[T]
	len int
}

type linkedNode[T any] struct {
	value T
	next  *linkedNode[T]
}

func NewLinked[T any]() *Linked[T] {
	return &Linked[T]{}
}

func (s *Linked[T]) Len() int { return s.len }

func (s *Linked[T]) Push(v T) {
	s.top = &linkedNode[T]{value: v, next: s.top}
	s.len++
}

func (s *Linked[T]) Pop() (T, bool) {
	var zero T
	if s.top == nil {
		return zero, false
	}
	v := s.top.value
	s.top = s.top.next
	s.len--
	return v, true
}

func (s *Linked[T]) Peek() (T, bool) {
	var zero T
	if s.top == nil {
		return zero, false
	}
	return s.top.value, true
}
