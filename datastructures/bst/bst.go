package bst

// Tree is a binary search tree of ints. Duplicate keys are rejected.
type Tree struct {
	root *node
	len  int
}

type node struct {
	key   int
	left  *node
	right *node
}

func New() *Tree {
	return &Tree{}
}

func (t *Tree) Len() int { return t.len }

func (t *Tree) Search(key int) bool {
	n := t.root
	for n != nil {
		switch {
		case key < n.key:
			n = n.left
		case key > n.key:
			n = n.right
		default:
			return true
		}
	}
	return false
}

func (t *Tree) Insert(key int) bool {
	if t.root == nil {
		t.root = &node{key: key}
		t.len++
		return true
	}
	n := t.root
	for {
		switch {
		case key < n.key:
			if n.left == nil {
				n.left = &node{key: key}
				t.len++
				return true
			}
			n = n.left
		case key > n.key:
			if n.right == nil {
				n.right = &node{key: key}
				t.len++
				return true
			}
			n = n.right
		default:
			return false
		}
	}
}

func (t *Tree) Delete(key int) bool {
	var deleted bool
	t.root, deleted = deleteNode(t.root, key)
	if deleted {
		t.len--
	}
	return deleted
}

func deleteNode(n *node, key int) (*node, bool) {
	if n == nil {
		return nil, false
	}
	switch {
	case key < n.key:
		var deleted bool
		n.left, deleted = deleteNode(n.left, key)
		return n, deleted
	case key > n.key:
		var deleted bool
		n.right, deleted = deleteNode(n.right, key)
		return n, deleted
	}

	switch {
	case n.left == nil:
		return n.right, true
	case n.right == nil:
		return n.left, true
	}

	succ := n.right
	for succ.left != nil {
		succ = succ.left
	}
	n.key = succ.key
	n.right, _ = deleteNode(n.right, succ.key)
	return n, true
}

func (t *Tree) InOrder() []int {
	out := make([]int, 0, t.len)
	var walk func(*node)
	walk = func(n *node) {
		if n == nil {
			return
		}
		walk(n.left)
		out = append(out, n.key)
		walk(n.right)
	}
	walk(t.root)
	return out
}
