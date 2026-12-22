package flyweight

import "testing"

func TestFactorySharesInstances(t *testing.T) {
	f := NewFactory()
	a := f.Get("X")
	b := f.Get("X")
	c := f.Get("Y")

	if a != b {
		t.Fatal("Get(X) returned two different flyweights")
	}
	if a == c {
		t.Fatal("Get(X) and Get(Y) returned the same flyweight")
	}
	if f.Count() != 2 {
		t.Fatalf("Count = %d, want 2", f.Count())
	}
	if got := a.Operation(1); got != "shared X 1" {
		t.Fatalf("Operation = %q", got)
	}
}

func TestUnshared(t *testing.T) {
	u := NewUnshared()
	if got := u.Operation(3); got != "unshared 3" {
		t.Fatalf("Operation = %q", got)
	}
}
