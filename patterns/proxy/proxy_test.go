package proxy

import "testing"

func TestProxy(t *testing.T) {
	var g Gift = NewProxy("mylove")
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"dolls", g.GiveDolls(), "mylove: dolls"},
		{"flowers", g.GiveFlowers(), "mylove: flowers"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}
