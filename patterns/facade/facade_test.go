package facade

import "testing"

func TestFacade(t *testing.T) {
	f := New()
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"A", f.MethodA(), "one+two"},
		{"B", f.MethodB(), "three"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}
