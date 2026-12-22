package channel

import (
	"reflect"
	"testing"
)

func TestTransfer(t *testing.T) {
	cases := []struct {
		n    int
		want []int
	}{
		{0, nil},
		{1, []int{0}},
		{5, []int{0, 1, 2, 3, 4}},
	}
	for _, tc := range cases {
		got := Transfer(tc.n)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("Transfer(%d) = %v, want %v", tc.n, got, tc.want)
		}
	}
}

func TestProduceConsume(t *testing.T) {
	queue := make(chan int, 3)
	Produce(queue, 3)
	got := Consume(queue)
	want := []int{0, 1, 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Consume = %v, want %v", got, want)
	}
}
