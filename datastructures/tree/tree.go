package tree

// Node is a binary tree node.
type Node[T any] struct {
	Value T
	Left  *Node[T]
	Right *Node[T]
}

func New[T any](v T) *Node[T] {
	return &Node[T]{Value: v}
}

func PreOrder[T any](n *Node[T]) []T {
	var out []T
	var walk func(*Node[T])
	walk = func(n *Node[T]) {
		if n == nil {
			return
		}
		out = append(out, n.Value)
		walk(n.Left)
		walk(n.Right)
	}
	walk(n)
	return out
}

func InOrder[T any](n *Node[T]) []T {
	var out []T
	var walk func(*Node[T])
	walk = func(n *Node[T]) {
		if n == nil {
			return
		}
		walk(n.Left)
		out = append(out, n.Value)
		walk(n.Right)
	}
	walk(n)
	return out
}

func PostOrder[T any](n *Node[T]) []T {
	var out []T
	var walk func(*Node[T])
	walk = func(n *Node[T]) {
		if n == nil {
			return
		}
		walk(n.Left)
		walk(n.Right)
		out = append(out, n.Value)
	}
	walk(n)
	return out
}
