package stack

import "testing"

func TestArray(t *testing.T) {
	s := NewArray[int](3)
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop on empty stack succeeded")
	}
	if _, ok := s.Peek(); ok {
		t.Fatal("Peek on empty stack succeeded")
	}

	for i := 1; i <= 3; i++ {
		if !s.Push(i) {
			t.Fatalf("Push(%d) failed", i)
		}
	}
	if s.Push(4) {
		t.Fatal("Push beyond capacity succeeded")
	}
	if s.Len() != 3 {
		t.Fatalf("Len = %d, want 3", s.Len())
	}
	if v, ok := s.Peek(); !ok || v != 3 {
		t.Fatalf("Peek = %v, %v", v, ok)
	}

	for _, want := range []int{3, 2, 1} {
		got, ok := s.Pop()
		if !ok || got != want {
			t.Fatalf("Pop = %v, %v; want %d, true", got, ok, want)
		}
	}
	if s.Len() != 0 {
		t.Fatalf("Len after pops = %d", s.Len())
	}
}

func TestLinked(t *testing.T) {
	s := NewLinked[string]()
	if s.Len() != 0 {
		t.Fatalf("new stack Len = %d", s.Len())
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop on empty stack succeeded")
	}

	for i := 0; i < 100; i++ {
		s.Push(string(rune('a' + i%26)))
	}
	if s.Len() != 100 {
		t.Fatalf("Len = %d, want 100", s.Len())
	}
	if v, ok := s.Peek(); !ok || v != string(rune('a'+99%26)) {
		t.Fatalf("Peek = %q, %v", v, ok)
	}

	count := 0
	for {
		_, ok := s.Pop()
		if !ok {
			break
		}
		count++
	}
	if count != 100 || s.Len() != 0 {
		t.Fatalf("popped %d items, Len = %d", count, s.Len())
	}
}

func TestNewArrayDefaultCapacity(t *testing.T) {
	s := NewArray[int](0)
	for i := 0; i < defaultCapacity; i++ {
		if !s.Push(i) {
			t.Fatalf("Push(%d) failed with default capacity", i)
		}
	}
	if s.Push(99) {
		t.Fatal("default-capacity stack accepted an extra value")
	}
}
