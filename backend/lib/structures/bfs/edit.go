package bfs

import "slices"

// Methods that change the tree after it's built. A vertex that is its own parent (other than the root) heads a
// detached piece: a part cut off the tree that isn't hung anywhere yet.

// Adds the cross edge a-b on both ends. Copies share the cross lists (see Copy), so the lists are replaced, never
// written in place
// Function created by claude
func (bt *BfsTree) AddCross(a, b uint32) {
	bt.Cross[a] = append(slices.Clip(bt.Cross[a]), b)
	bt.Cross[b] = append(slices.Clip(bt.Cross[b]), a)
}

// Removes the cross edge a-b from both ends. Like AddCross, it replaces the lists instead of writing in them
// Function created by claude
func (bt *BfsTree) DelCross(a, b uint32) {
	bt.Cross[a] = without(bt.Cross[a], b)
	bt.Cross[b] = without(bt.Cross[b], a)
}

// A new list holding `s` without `x`, in the same order. `s` itself when it doesn't hold `x`
// Function created by claude
func without(s []uint32, x uint32) []uint32 {
	if !slices.Contains(s, x) {
		return s
	}

	out := make([]uint32, 0, len(s)-1)
	for _, y := range s {
		if y != x {
			out = append(out, y)
		}
	}
	return out
}

// Makes `son` the only son of `parent`. Their cross edge becomes a tree edge
// Function created by claude
func (bt *BfsTree) Link(parent, son uint32) {
	bt.Sons[parent] = bt.Sons[parent][:0]
	bt.Hang(parent, son)
}

// Adds `son` to the sons of `parent`, keeping the others. Their cross edge becomes a tree edge
// Function created by claude
func (bt *BfsTree) Hang(parent, son uint32) {
	bt.DelCross(parent, son)
	bt.Sons[parent] = append(bt.Sons[parent], son)
	bt.Parent[son] = parent
}

// Cuts `v` from its parent, leaving it at the top of a detached piece. Their tree edge becomes a cross edge
// Function created by claude
func (bt *BfsTree) Cut(v uint32) {
	p := bt.Parent[v]
	if p == v {
		return
	}

	bt.Sons[p] = slices.DeleteFunc(bt.Sons[p], func(s uint32) bool { return s == v })
	bt.AddCross(p, v)
	bt.Parent[v] = v
}

// Gives the chain from `v` down to its tail the branch `id`
// Function created by claude
func (bt *BfsTree) SetBranch(v, id uint32) {
	bt.VertBranch[v] = id
	for len(bt.Sons[v]) == 1 {
		v = bt.Sons[v][0]
		bt.VertBranch[v] = id
	}
}

// The vertices from `from` down to `to` through only sons, or nil if `to` isn't below `from`
// Function created by claude
func (bt *BfsTree) ChainBetween(from, to uint32) []uint32 {
	path := []uint32{from}
	for from != to {
		if len(bt.Sons[from]) != 1 {
			return nil
		}
		from = bt.Sons[from][0]
		path = append(path, from)
	}
	return path
}

// The last vertex of the chain from `v`: a leaf or a fork
// Function created by claude
func (bt *BfsTree) TailOf(v uint32) uint32 {
	for len(bt.Sons[v]) == 1 {
		v = bt.Sons[v][0]
	}
	return v
}

// Whether `branch` holds `v` or one of its ancestors. Walks up one branch at a time
func (bt *BfsTree) IsAncestorBranch(branch, v uint32) bool {
	for {
		br := bt.VertBranch[v]
		if br == branch {
			return true
		}

		head := bt.BranchHead[br]
		if bt.Parent[head] == head {
			return false
		}
		v = bt.Parent[head]
	}
}

// Whether `v` hangs from the root, and not from a detached piece
// Function created by claude
func (bt *BfsTree) Attached(v uint32) bool {
	for bt.Parent[v] != v {
		v = bt.Parent[v]
	}
	return v == bt.Root
}

// The tops of the detached pieces
// Function created by claude
func (bt *BfsTree) Detached() []uint32 {
	tops := []uint32{}
	for v := range bt.VertCount {
		if v != bt.Root && bt.Parent[v] == v {
			tops = append(tops, v)
		}
	}
	return tops
}
