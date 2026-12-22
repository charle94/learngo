package interpreter

import "testing"

func TestParseAndInterpret(t *testing.T) {
	cases := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"3", 3, false},
		{"3 4 +", 7, false},
		{"3 4 + 2 -", 5, false},
		{"10 2 - 3 -", 5, false},
		{"", 0, true},
		{"+", 0, true},
		{"1 +", 0, true},
		{"1 2", 0, true},
		{"1 x +", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			expr, err := Parse(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected parse error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := expr.Interpret()
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("Interpret = %d, want %d", got, tc.want)
			}
		})
	}
}
