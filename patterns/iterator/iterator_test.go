package iterator

import (
	"reflect"
	"testing"
)

func TestForward(t *testing.T) {
	agg := NewAggregate([]string{"one", "two", "three"})
	it := agg.Iterator()
	var got []string
	for v, ok := it.First(); ok; it.Next() {
		v, ok = it.Current()
		if !ok {
			break
		}
		got = append(got, v)
	}
	want := []string{"one", "two", "three"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("forward = %v, want %v", got, want)
	}
}

func TestBackward(t *testing.T) {
	agg := NewAggregate([]string{"one", "two", "three", "four", "five"})
	it := agg.Iterator()
	var got []string
	for v, ok := it.Last(); ok; it.Prev() {
		v, ok = it.Current()
		if !ok {
			break
		}
		got = append(got, v)
	}
	want := []string{"five", "four", "three", "two", "one"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("backward = %v, want %v", got, want)
	}
}

func TestEmpty(t *testing.T) {
	it := NewAggregate(nil).Iterator()
	if _, ok := it.First(); ok {
		t.Fatal("First on empty iterator succeeded")
	}
	if _, ok := it.Last(); ok {
		t.Fatal("Last on empty iterator succeeded")
	}
	if !it.Done() {
		t.Fatal("empty iterator should be done")
	}
}
