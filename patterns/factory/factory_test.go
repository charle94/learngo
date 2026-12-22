package factory

import "testing"

func TestFactory(t *testing.T) {
	cases := []struct {
		name    string
		factory Factory
		kind    string
		sweep   string
		wash    string
	}{
		{"undergraduate", UndergraduateFactory{}, "undergraduate", "undergraduate sweep", "undergraduate wash"},
		{"volunteer", VolunteerFactory{}, "volunteer", "volunteer sweep", "volunteer wash"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := tc.factory.Create()
			if w.Kind() != tc.kind {
				t.Fatalf("Kind = %q, want %q", w.Kind(), tc.kind)
			}
			if w.Sweep() != tc.sweep {
				t.Fatalf("Sweep = %q, want %q", w.Sweep(), tc.sweep)
			}
			if w.Wash() != tc.wash {
				t.Fatalf("Wash = %q, want %q", w.Wash(), tc.wash)
			}
		})
	}
}
