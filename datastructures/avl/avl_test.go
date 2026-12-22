package avl

import (
	"reflect"
	"testing"
)

func TestAVLInsertKeepsBalance(t *testing.T) {
	tr := New()
	// Ascending inserts would degenerate a plain BST; AVL must stay balanced.
	for i := 1; i <= 15; i++ {
		if !tr.Insert(i) {
			t.Fatalf("Insert(%d) failed", i)
		}
		if !tr.Balanced() {
			t.Fatalf("tree unbalanced after Insert(%d)", i)
		}
	}
	if tr.Insert(8) {
		t.Fatal("duplicate Insert succeeded")
	}

	want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	if got := tr.InOrder(); !reflect.DeepEqual(got, want) {
		t.Fatalf("InOrder = %v, want %v", got, want)
	}
	for _, k := range want {
		if !tr.Search(k) {
			t.Fatalf("Search(%d) = false", k)
		}
	}
	if tr.Search(16) {
		t.Fatal("Search(16) = true")
	}
}

func TestAVLDelete(t *testing.T) {
	tr := New()
	for _, k := range []int{9, 5, 10, 0, 6, 11, -1, 1, 2} {
		tr.Insert(k)
	}

	cases := []struct {
		key int
		ok  bool
	}{
		{10, true},
		{0, true},
		{9, true},
		{42, false},
	}
	for _, tc := range cases {
		if got := tr.Delete(tc.key); got != tc.ok {
			t.Fatalf("Delete(%d) = %v, want %v", tc.key, got, tc.ok)
		}
		if !tr.Balanced() {
			t.Fatalf("tree unbalanced after Delete(%d)", tc.key)
		}
		if tc.ok && tr.Search(tc.key) {
			t.Fatalf("Search(%d) still true after delete", tc.key)
		}
	}

	want := []int{-1, 1, 2, 5, 6, 11}
	if got := tr.InOrder(); !reflect.DeepEqual(got, want) {
		t.Fatalf("InOrder = %v, want %v", got, want)
	}
}

func TestAVLEmpty(t *testing.T) {
	tr := New()
	if tr.Search(1) || tr.Delete(1) || !tr.Balanced() {
		t.Fatal("empty tree behaved as non-empty")
	}
}
