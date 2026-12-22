package sort

import (
	"reflect"
	"testing"
)

func TestSorts(t *testing.T) {
	algorithms := []struct {
		name string
		fn   func([]int)
	}{
		{"Bubble", Bubble},
		{"BubbleOptimized", BubbleOptimized},
		{"Selection", Selection},
		{"Insertion", Insertion},
		{"Shell", Shell},
		{"Quick", Quick},
	}

	cases := []struct {
		name string
		in   []int
		want []int
	}{
		{"empty", []int{}, []int{}},
		{"single", []int{7}, []int{7}},
		{"sorted", []int{1, 2, 3, 4}, []int{1, 2, 3, 4}},
		{"reverse", []int{4, 3, 2, 1}, []int{1, 2, 3, 4}},
		{"duplicates", []int{3, 1, 3, 2, 1}, []int{1, 1, 2, 3, 3}},
		{"negatives", []int{0, -2, 5, -2, 3}, []int{-2, -2, 0, 3, 5}},
		{"sample", []int{9, 1, 5, 7, 4, 8, 10, 12, 16, 11, 13}, []int{1, 4, 5, 7, 8, 9, 10, 11, 12, 13, 16}},
	}

	for _, alg := range algorithms {
		for _, tc := range cases {
			t.Run(alg.name+"/"+tc.name, func(t *testing.T) {
				got := make([]int, len(tc.in))
				copy(got, tc.in)
				alg.fn(got)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("%s(%v) = %v, want %v", alg.name, tc.in, got, tc.want)
				}
			})
		}
	}
}
