package search

import (
	"reflect"
	"testing"
)

func TestBinary(t *testing.T) {
	from := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	cases := []struct {
		name   string
		from   []int
		target int
		want   int
	}{
		{"empty", nil, 1, -1},
		{"found first", from, 0, 0},
		{"found last", from, 9, 9},
		{"found mid", from, 4, 4},
		{"missing low", from, -1, -1},
		{"missing high", from, 10, -1},
		{"single hit", []int{5}, 5, 0},
		{"single miss", []int{5}, 4, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Binary(tc.from, tc.target); got != tc.want {
				t.Fatalf("Binary(%v, %d) = %d, want %d", tc.from, tc.target, got, tc.want)
			}
		})
	}
}

func TestInterpolation(t *testing.T) {
	from := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	cases := []struct {
		name   string
		from   []int
		target int
		want   int
	}{
		{"empty", nil, 1, -1},
		{"found first", from, 0, 0},
		{"found last", from, 9, 9},
		{"found mid", from, 5, 5},
		{"missing", from, 11, -1},
		{"all equal hit", []int{3, 3, 3}, 3, 0},
		{"all equal miss", []int{3, 3, 3}, 2, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Interpolation(tc.from, tc.target); got != tc.want {
				t.Fatalf("Interpolation(%v, %d) = %d, want %d", tc.from, tc.target, got, tc.want)
			}
		})
	}
}

func TestFibonacci(t *testing.T) {
	from := []int{0, 1, 16, 24, 35, 47, 59, 62, 73, 88, 99}
	cases := []struct {
		name   string
		from   []int
		target int
		want   int
	}{
		{"empty", nil, 1, -1},
		{"found first", from, 0, 0},
		{"found last", from, 99, 10},
		{"found mid", from, 47, 5},
		{"missing", from, 9, -1},
		{"single hit", []int{8}, 8, 0},
		{"single miss", []int{8}, 7, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Fibonacci(tc.from, tc.target); got != tc.want {
				t.Fatalf("Fibonacci(%v, %d) = %d, want %d", tc.from, tc.target, got, tc.want)
			}
		})
	}
}

func TestFibHelpers(t *testing.T) {
	cases := []struct {
		n    int
		want int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 2},
		{4, 3},
		{5, 5},
		{6, 8},
	}
	for _, tc := range cases {
		if got := fib(tc.n); got != tc.want {
			t.Fatalf("fib(%d) = %d, want %d", tc.n, got, tc.want)
		}
	}

	got := fibSlice(5)
	want := []int{0, 1, 1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fibSlice(5) = %v, want %v", got, want)
	}
}
