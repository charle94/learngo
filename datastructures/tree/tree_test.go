package tree

import (
	"reflect"
	"testing"
)

func sample() *Node[int] {
	//       1
	//      / \
	//     2   3
	//    / \
	//   4   5
	root := New(1)
	root.Left = New(2)
	root.Right = New(3)
	root.Left.Left = New(4)
	root.Left.Right = New(5)
	return root
}

func TestTraversals(t *testing.T) {
	root := sample()
	cases := []struct {
		name string
		got  []int
		want []int
	}{
		{"preorder", PreOrder(root), []int{1, 2, 4, 5, 3}},
		{"inorder", InOrder(root), []int{4, 2, 5, 1, 3}},
		{"postorder", PostOrder(root), []int{4, 5, 2, 3, 1}},
		{"nil preorder", PreOrder[int](nil), nil},
		{"nil inorder", InOrder[int](nil), nil},
		{"nil postorder", PostOrder[int](nil), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !reflect.DeepEqual(tc.got, tc.want) {
				t.Fatalf("got %v, want %v", tc.got, tc.want)
			}
		})
	}
}
