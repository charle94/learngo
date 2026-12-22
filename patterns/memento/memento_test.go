package memento

import "testing"

func TestMemento(t *testing.T) {
	o := &Originator{State: "on"}
	if o.Show() != "on" {
		t.Fatalf("Show = %q, want on", o.Show())
	}

	c := &Caretaker{}
	c.Keep(o.Save())

	o.State = "off"
	if o.Show() != "off" {
		t.Fatalf("Show = %q, want off", o.Show())
	}

	o.Restore(c.Memento())
	if o.Show() != "on" {
		t.Fatalf("after restore Show = %q, want on", o.Show())
	}
}
