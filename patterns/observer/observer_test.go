package observer

import "testing"

func TestObserver(t *testing.T) {
	s := &ConcreteSubject{}
	o1 := NewObserver("1", s)
	o2 := NewObserver("2", s)
	s.Attach(o1)
	s.Attach(o2)

	s.SetState("watch")
	if o1.State() != "watch" || o2.State() != "watch" {
		t.Fatalf("states = %q, %q", o1.State(), o2.State())
	}

	s.Detach(o1)
	s.SetState("watchover")
	if o1.State() != "watch" {
		t.Fatalf("detached observer updated to %q", o1.State())
	}
	if o2.State() != "watchover" {
		t.Fatalf("attached observer state = %q, want watchover", o2.State())
	}
}
