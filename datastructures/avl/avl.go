package avl

// Tree is an AVL tree of ints. Duplicate keys are rejected.
type Tree struct {
	root *node
	len  int
}

type node struct {
	key    int
	height int
	left   *node
	right  *node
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
	var inserted bool
	t.root, inserted = insert(t.root, key)
	if inserted {
		t.len++
	}
	return inserted
}

func (t *Tree) Delete(key int) bool {
	var deleted bool
	t.root, deleted = deleteNode(t.root, key)
	if deleted {
		t.len--
	}
	return deleted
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

// Balanced reports whether every node satisfies the AVL height invariant.
func (t *Tree) Balanced() bool {
	ok, _ := balanced(t.root)
	return ok
}

func insert(n *node, key int) (*node, bool) {
	if n == nil {
		return &node{key: key, height: 1}, true
	}
	var inserted bool
	switch {
	case key < n.key:
		n.left, inserted = insert(n.left, key)
	case key > n.key:
		n.right, inserted = insert(n.right, key)
	default:
		return n, false
	}
	if !inserted {
		return n, false
	}
	return rebalance(n), true
}

func deleteNode(n *node, key int) (*node, bool) {
	if n == nil {
		return nil, false
	}
	var deleted bool
	switch {
	case key < n.key:
		n.left, deleted = deleteNode(n.left, key)
	case key > n.key:
		n.right, deleted = deleteNode(n.right, key)
	default:
		deleted = true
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
	}
	if !deleted {
		return n, false
	}
	return rebalance(n), true
}

func rebalance(n *node) *node {
	updateHeight(n)
	bf := balanceFactor(n)
	switch {
	case bf > 1 && balanceFactor(n.left) >= 0:
		return rotateRight(n)
	case bf > 1:
		n.left = rotateLeft(n.left)
		return rotateRight(n)
	case bf < -1 && balanceFactor(n.right) <= 0:
		return rotateLeft(n)
	case bf < -1:
		n.right = rotateRight(n.right)
		return rotateLeft(n)
	}
	return n
}

func rotateRight(y *node) *node {
	x := y.left
	t2 := x.right
	x.right = y
	y.left = t2
	updateHeight(y)
	updateHeight(x)
	return x
}

func rotateLeft(x *node) *node {
	y := x.right
	t2 := y.left
	y.left = x
	x.right = t2
	updateHeight(x)
	updateHeight(y)
	return y
}

func height(n *node) int {
	if n == nil {
		return 0
	}
	return n.height
}

func updateHeight(n *node) {
	lh, rh := height(n.left), height(n.right)
	if lh > rh {
		n.height = lh + 1
	} else {
		n.height = rh + 1
	}
}

func balanceFactor(n *node) int {
	if n == nil {
		return 0
	}
	return height(n.left) - height(n.right)
}

func balanced(n *node) (bool, int) {
	if n == nil {
		return true, 0
	}
	lok, lh := balanced(n.left)
	rok, rh := balanced(n.right)
	h := lh
	if rh > h {
		h = rh
	}
	diff := lh - rh
	if diff < 0 {
		diff = -diff
	}
	return lok && rok && diff <= 1, h + 1
}
