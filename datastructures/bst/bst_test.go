package bst

import (
	"reflect"
	"testing"
)

func TestBST(t *testing.T) {
	tr := New()
	keys := []int{62, 88, 58, 47, 35, 73, 51, 99, 37, 93}
	for _, k := range keys {
		if !tr.Insert(k) {
			t.Fatalf("Insert(%d) failed", k)
		}
	}
	if tr.Insert(62) {
		t.Fatal("duplicate Insert succeeded")
	}
	if tr.Len() != len(keys) {
		t.Fatalf("Len = %d, want %d", tr.Len(), len(keys))
	}

	for _, k := range keys {
		if !tr.Search(k) {
			t.Fatalf("Search(%d) = false", k)
		}
	}
	if tr.Search(100) {
		t.Fatal("Search(100) = true")
	}

	want := []int{35, 37, 47, 51, 58, 62, 73, 88, 93, 99}
	if got := tr.InOrder(); !reflect.DeepEqual(got, want) {
		t.Fatalf("InOrder = %v, want %v", got, want)
	}

	if !tr.Insert(100) || !tr.Insert(1) {
		t.Fatal("Insert of new keys failed")
	}

	deletes := []struct {
		key  int
		ok   bool
		want []int
	}{
		{1, true, []int{35, 37, 47, 51, 58, 62, 73, 88, 93, 99, 100}},
		{99, true, []int{35, 37, 47, 51, 58, 62, 73, 88, 93, 100}},
		{62, true, []int{35, 37, 47, 51, 58, 73, 88, 93, 100}},
		{7, false, []int{35, 37, 47, 51, 58, 73, 88, 93, 100}},
	}
	for _, tc := range deletes {
		if got := tr.Delete(tc.key); got != tc.ok {
			t.Fatalf("Delete(%d) = %v, want %v", tc.key, got, tc.ok)
		}
		if got := tr.InOrder(); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("after Delete(%d) InOrder = %v, want %v", tc.key, got, tc.want)
		}
	}
}

func TestBSTEmpty(t *testing.T) {
	tr := New()
	if tr.Search(1) || tr.Delete(1) || tr.Len() != 0 {
		t.Fatal("empty tree reported a hit")
	}
	if got := tr.InOrder(); len(got) != 0 {
		t.Fatalf("empty InOrder = %v", got)
	}
}
