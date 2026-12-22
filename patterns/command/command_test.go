package command

import (
	"reflect"
	"testing"
)

func TestInvoker(t *testing.T) {
	inv := &Invoker{}
	inv.Add(NewGrillCommand())
	inv.Add(NewRequestCommand())
	got := inv.Execute()
	want := []string{"grill", "execute request"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Execute = %v, want %v", got, want)
	}
}

func TestEmptyCommand(t *testing.T) {
	if got := NewCommand(nil).Execute(); got != "" {
		t.Fatalf("nil receiver Execute = %q", got)
	}
	if got := (&Invoker{}).Execute(); len(got) != 0 {
		t.Fatalf("empty invoker Execute = %v", got)
	}
}
