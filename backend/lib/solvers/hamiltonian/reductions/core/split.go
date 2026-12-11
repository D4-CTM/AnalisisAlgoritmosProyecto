package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"context"
	"math"
	"slices"
)

// dummyLabel is the label of a split's dummy vertex, which has no vertex of the parent behind it.
const dummyLabel = math.MaxUint32

// Local labels of a split's child: the cut vertices, then the dummy, then the side.
const (
	childA     = 0
	childB     = 1
	childDummy = 2
)

// Split solves s through its most balanced 2-vertex cut {a, b}. A Hamiltonian cycle goes from a to b through one side
// and back through the other, so each side, with a and b and a dummy vertex joined only to them, has a Hamiltonian
// cycle exactly when the side has a path from a to b through all of it. Each child is solved on its own, the smaller
// first, and their two paths are stitched into the cycle; a child proven to have none proves s has none.
//
// When the smaller child is not found, s can't be found through the split either, so the bigger child only gets its
// reductions, in case they prove there is no cycle, and s is left to its own build: a split that fails costs little
// more than not splitting. It reports whether the split settled s.
//
// solve runs a whole solver on a child, which may split again; reduce runs only its reductions. The children's random
// generators start from seed.
func Split(ctx context.Context, s *pathcover.State, seed uint64, solve, reduce func(context.Context, *pathcover.State) error) (bool, error) {
	a, b, sides, ok := BalancedCut(s)
	if !ok {
		return false, nil
	}

	var children [2]*pathcover.State
	for i, side := range sides {
		child := ChildState(s, a, b, side, seed)
		if i == 1 && children[0] == nil {
			if err := reduce(ctx, child); err != nil {
				return true, err
			}
			if child.Status == pathcover.ProvenNone {
				s.Status = pathcover.ProvenNone
				return true, nil
			}
			return false, nil
		}

		if err := solve(ctx, child); err != nil {
			return true, err
		}

		switch child.Status {
		case pathcover.ProvenNone:
			s.Status = pathcover.ProvenNone
			return true, nil
		case pathcover.Found:
			children[i] = child
		}
	}

	if children[0] != nil && children[1] != nil {
		s.Status = pathcover.Found
		s.Cycle = Stitch(children[0], children[1])
	}

	return true, nil
}

// BalancedCut finds, among the cuts {a, b} that separate a DFS subtree (as in twoCut), the one whose smaller side is
// largest, and returns a, b and the two sides, the smaller first. Both sides need 2 vertices or more, so each child is
// smaller than s. The subtree is one side; everything else but a and b is the other.
func BalancedCut(s *pathcover.State) (a, b uint32, sides [2][]uint32, ok bool) {
	if s.N < 6 {
		return 0, 0, sides, false
	}

	lp := NewLowpoints(s, 0)
	if !lp.Reached() {
		return 0, 0, sides, false
	}

	best, bestSize := uint32(0), int32(1)
	for _, r := range lp.Order[1:] {
		p := lp.Parent[r]
		smaller := min(lp.Size[r], int32(s.N)-2-lp.Size[r])
		if lp.Low1[r] < lp.Num[p] && lp.Low2[r] >= lp.Num[p] && smaller > bestSize {
			best, bestSize = r, smaller
		}
	}
	if bestSize < 2 {
		return 0, 0, sides, false
	}

	b = lp.Parent[best]
	a = lp.Order[lp.Low1[best]]
	subtree := lp.Order[lp.Num[best] : lp.Num[best]+lp.Size[best]]
	var rest []uint32
	for v := range uint32(s.N) {
		if v != a && v != b && !slices.Contains(subtree, v) {
			rest = append(rest, v)
		}
	}

	sides = [2][]uint32{slices.Clone(subtree), rest}
	if len(rest) < len(subtree) {
		sides[0], sides[1] = sides[1], sides[0]
	}
	return a, b, sides, true
}

// ChildState builds the child of s for one side of the cut {a, b}: the side's edges and those to a and b, with a dummy
// vertex joined to a and b. The edge a-b stays out, since no cycle through the dummy can use it. Label maps each child
// vertex to its vertex in s.
func ChildState(s *pathcover.State, a, b uint32, side []uint32, seed uint64) *pathcover.State {
	c := pathcover.NewEmptyState(len(side)+3, seed)
	c.Label = append([]uint32{a, b, dummyLabel}, side...)

	local := make(map[uint32]uint32, c.N)
	for i, v := range c.Label {
		if i != childDummy {
			local[v] = uint32(i)
		}
	}

	for i, v := range c.Label {
		if i == childDummy {
			continue
		}
		for u := range s.Adj[v].All() {
			if j, in := local[u]; in && !(i <= childB && j <= childB) {
				c.Adj[i].Add(j)
			}
		}
	}
	for _, end := range []uint32{childA, childB} {
		c.Adj[end].Add(childDummy)
		c.Adj[childDummy].Add(end)
	}

	c.Start()
	return c
}

// Stitch joins the cycles of two found children of the same cut {a, b} into the parent's cycle: the first child's
// path from a to b, then the second's back from b to a, in the parent's labels.
func Stitch(first, second *pathcover.State) []uint32 {
	there, back := pathAroundDummy(first), pathAroundDummy(second)
	back = slices.Clone(back[1 : len(back)-1])
	slices.Reverse(back)

	return append(there, back...)
}

// pathAroundDummy drops the dummy from the child's cycle and returns what is left as a path from a to b, in the
// parent's labels.
func pathAroundDummy(c *pathcover.State) []uint32 {
	i := slices.Index(c.Cycle, childDummy)
	path := append(slices.Clone(c.Cycle[i+1:]), c.Cycle[:i]...)
	if path[0] != childA {
		slices.Reverse(path)
	}

	for k, v := range path {
		path[k] = c.Label[v]
	}
	return path
}
