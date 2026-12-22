package singleton

import (
	"sync"
	"testing"
)

func TestGetReturnsSameInstance(t *testing.T) {
	a := Get()
	b := Get()
	if a != b {
		t.Fatal("Get returned two different pointers")
	}
	if a.Name != "john" {
		t.Fatalf("Name = %q, want john", a.Name)
	}
}

func TestGetConcurrent(t *testing.T) {
	const n = 32
	got := make([]*Instance, n)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			got[i] = Get()
		}(i)
	}
	wg.Wait()
	for i := 1; i < n; i++ {
		if got[i] != got[0] {
			t.Fatalf("goroutine %d saw a different instance", i)
		}
	}
}
