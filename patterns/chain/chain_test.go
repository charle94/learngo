package chain

import "testing"

func TestChain(t *testing.T) {
	h1 := NewHandler1()
	h2 := NewHandler2()
	h1.SetNext(h2)

	cases := []struct {
		choice int
		want   string
	}{
		{5, "handler1"},
		{19, "handler2"},
		{10, ""},
		{0, ""},
		{20, ""},
	}
	for _, tc := range cases {
		if got := h1.Handle(tc.choice); got != tc.want {
			t.Fatalf("Handle(%d) = %q, want %q", tc.choice, got, tc.want)
		}
	}
}
