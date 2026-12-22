package simplefactory

import (
	"errors"
	"testing"
)

func TestNew(t *testing.T) {
	cases := []struct {
		name    string
		op      string
		data    []float64
		want    float64
		wantErr error
	}{
		{"add", "+", []float64{1, 2, 3}, 6, nil},
		{"sub", "-", []float64{1, 3, 6, 9}, -17, nil},
		{"mul", "*", []float64{2, 3, 4}, 24, nil},
		{"div", "/", []float64{1, 2, 4}, 0.125, nil},
		{"div sample", "divi", []float64{1, 32}, 0, ErrUnknownOp},
		{"div name", "div", []float64{1, 32}, 0.03125, nil},
		{"unknown", "pow", []float64{2, 3}, 0, ErrUnknownOp},
		{"sub empty", "-", nil, 0, ErrNoData},
		{"div empty", "/", nil, 0, ErrNoData},
		{"div zero", "/", []float64{1, 0}, 0, ErrDivZero},
		{"add empty", "+", nil, 0, nil},
		{"mul empty", "*", nil, 1, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			op, err := New(tc.op, tc.data...)
			if tc.wantErr != nil && tc.op != "-" && tc.op != "/" {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("New error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := op.Result()
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Result error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("Result = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRegistered(t *testing.T) {
	op, err := NewRegistered("/", 1, 2, 3, 4)
	if err != nil {
		t.Fatal(err)
	}
	got, err := op.Result()
	if err != nil {
		t.Fatal(err)
	}
	if got != 0.041666666666666664 {
		t.Fatalf("Result = %v", got)
	}

	if _, err := NewRegistered("?", 1); !errors.Is(err, ErrUnknownOp) {
		t.Fatalf("unknown registered op error = %v", err)
	}
}
