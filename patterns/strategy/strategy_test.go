package strategy

import (
	"errors"
	"testing"
)

func TestStrategy(t *testing.T) {
	cases := []struct {
		name    string
		kind    string
		data    []float64
		money   float64
		want    float64
		wantErr error
	}{
		{"normal", "normal", nil, 30, 30, nil},
		{"discount", "discount", []float64{0.8}, 100, 80, nil},
		{"return", "return", []float64{10, 3}, 30, 21, nil},
		{"return below", "return", []float64{300, 100}, 200, 200, nil},
		{"missing discount", "discount", nil, 10, 0, ErrNeedDiscount},
		{"missing return", "return", []float64{10}, 10, 0, ErrNeedReturn},
		{"unknown", "vip", nil, 10, 0, ErrUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, err := New(tc.kind, tc.data...)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("New error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := ctx.Result(tc.money); got != tc.want {
				t.Fatalf("Result(%v) = %v, want %v", tc.money, got, tc.want)
			}
		})
	}
}
