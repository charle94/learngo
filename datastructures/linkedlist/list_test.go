package linkedlist

import (
	"reflect"
	"testing"
)

func TestList(t *testing.T) {
	l := New[int]()
	if l.Len() != 0 {
		t.Fatalf("empty Len = %d", l.Len())
	}

	l.PushBack(1)
	l.PushBack(3)
	l.PushFront(0)
	if !l.Insert(2, 2) {
		t.Fatal("Insert(2, 2) failed")
	}
	if l.Insert(-1, 9) || l.Insert(5, 9) {
		t.Fatal("Insert accepted an out-of-range index")
	}

	want := []int{0, 1, 2, 3}
	if got := l.Values(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Values = %v, want %v", got, want)
	}

	if v, ok := l.Get(2); !ok || v != 2 {
		t.Fatalf("Get(2) = %v, %v", v, ok)
	}
	if _, ok := l.Get(4); ok {
		t.Fatal("Get(4) succeeded on a 4-element list")
	}

	if !l.Delete(1) {
		t.Fatal("Delete(1) failed")
	}
	if l.Delete(3) {
		t.Fatal("Delete accepted an out-of-range index")
	}
	want = []int{0, 2, 3}
	if got := l.Values(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after Delete Values = %v, want %v", got, want)
	}
	if l.Len() != 3 {
		t.Fatalf("Len = %d, want 3", l.Len())
	}
}

func TestListDeleteHeadAndTail(t *testing.T) {
	l := New[string]()
	l.PushBack("a")
	l.PushBack("b")
	l.PushBack("c")
	if !l.Delete(0) || !l.Delete(1) {
		t.Fatal("delete head/tail failed")
	}
	if got := l.Values(); !reflect.DeepEqual(got, []string{"b"}) {
		t.Fatalf("Values = %v, want [b]", got)
	}
}
