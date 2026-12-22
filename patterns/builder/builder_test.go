package builder

import "testing"

func TestDirector(t *testing.T) {
	cases := []struct {
		name string
		b    Builder
		body string
	}{
		{"thin", NewThinBuilder(), "thin body"},
		{"fat", NewFatBuilder(), "fat body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := &Director{}
			d.Set(tc.b)
			p := d.Build()
			if p.Body != tc.body {
				t.Fatalf("Body = %q, want %q", p.Body, tc.body)
			}
			if p.Head == "" || p.ArmLeft == "" || p.ArmRight == "" || p.LegLeft == "" || p.LegRight == "" {
				t.Fatalf("incomplete person: %+v", p)
			}
		})
	}
}
