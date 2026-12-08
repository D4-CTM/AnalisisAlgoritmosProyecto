package bfs

import (
	"backend/lib/structures/graphs/graph"
	"slices"
	"testing"
)

func TestEdit(t *testing.T) {
	// 0 - 1 - 2 - 3 plus 1-3: the BFS gives 0 → 1 → {2, 3}, and 2-3 is the cross edge
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {1, 3}}
	bt, err := CreateBfsTree(build(t, graph.MATRIX, 4, edges), 0, -1, true)
	if err != nil {
		t.Fatal(err)
	}

	if got := bt.ChainBetween(0, 1); !slices.Equal(got, []uint32{0, 1}) {
		t.Fatalf("ChainBetween(0, 1) = %v", got)
	}
	if bt.ChainBetween(2, 0) != nil || bt.TailOf(0) != 1 {
		t.Fatalf("ChainBetween(2, 0) = %v, TailOf(0) = %d", bt.ChainBetween(2, 0), bt.TailOf(0))
	}

	// Cut 3 off 1, hang it under 2: 1-3 becomes a cross edge and 2-3 a tree edge
	bt.Cut(3)
	if bt.Parent[3] != 3 || !slices.Equal(bt.Detached(), []uint32{3}) || !slices.Contains(bt.Cross[1], 3) {
		t.Fatalf("after Cut: parent %d, detached %v, cross %v", bt.Parent[3], bt.Detached(), bt.Cross)
	}
	bt.Link(2, 3)
	if bt.Parent[3] != 2 || len(bt.Detached()) != 0 || slices.Contains(bt.Cross[2], 3) || !bt.Attached(3) {
		t.Fatalf("after Link: parent %d, cross %v", bt.Parent[3], bt.Cross)
	}
	if !bt.IsAncestorBranch(bt.VertBranch[0], 3) {
		t.Fatalf("the root's branch should be above 3")
	}
	// Hang keeps 1's son 2: cut 3 off 2 and hang it back under 1, next to 2
	bt.Cut(3)
	bt.Hang(1, 3)
	if bt.Parent[3] != 1 || !slices.Equal(bt.Sons[1], []uint32{2, 3}) || slices.Contains(bt.Cross[1], 3) {
		t.Fatalf("after Hang: parent %d, sons %v, cross %v", bt.Parent[3], bt.Sons[1], bt.Cross)
	}
}

// Copies share the cross lists: an edit on one must never show on the other, even on a list with spare capacity
func TestCopyCross(t *testing.T) {
	// 0 → {1, 2, 3, 4} with 1-2, 1-3 and 1-4 as cross edges
	edges := [][2]uint32{{0, 1}, {0, 2}, {0, 3}, {0, 4}, {1, 2}, {1, 3}, {1, 4}}
	bt, err := CreateBfsTree(build(t, graph.MATRIX, 5, edges), 0, -1, true)
	if err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(bt.Cross[1])

	c := bt.Copy()
	c.DelCross(1, 3)
	c.AddCross(1, 0)
	bt.AddCross(1, 4)
	if !slices.Equal(c.Cross[1], []uint32{2, 4, 0}) {
		t.Fatalf("copy's cross[1] = %v, want [2 4 0]", c.Cross[1])
	}
	if !slices.Equal(bt.Cross[1], append(before, 4)) || !slices.Contains(bt.Cross[3], 1) {
		t.Fatalf("original's cross[1] = %v, cross[3] = %v: the copy's edits leaked", bt.Cross[1], bt.Cross[3])
	}
}

// A BFS tree of the line 0 - 1 - … - n-1, plus the cross edges `extra`: a BFS never leaves a cross edge that far up
func lineTree(t *testing.T, n uint32, extra ...[2]uint32) *BfsTree {
	t.Helper()
	edges := [][2]uint32{}
	for v := range n - 1 {
		edges = append(edges, [2]uint32{v, v + 1})
	}
	bt, err := CreateBfsTree(build(t, graph.MATRIX, n, edges), 0, -1, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range extra {
		bt.AddCross(e[0], e[1])
	}
	return bt
}

func TestRotations(t *testing.T) {
	// 0 → 1 → 2 → 3 → 4 plus 4-1: becomes 0 → 1 → 4 → 3 → 2, and 1-2 the cross edge
	bt := lineTree(t, 5, [2]uint32{4, 1})
	if bt.PosaRotation(3, 0) {
		t.Fatalf("3 isn't adjacent to 0")
	}
	if !bt.PosaRotation(4, 1) {
		t.Fatalf("rotation refused")
	}
	if got := bt.ChainBetween(0, 2); !slices.Equal(got, []uint32{0, 1, 4, 3, 2}) || len(bt.Sons[2]) != 0 {
		t.Fatalf("line %v, sons of 2 %v", got, bt.Sons[2])
	}
	if !slices.Equal(bt.Cross[1], []uint32{2}) || !slices.Equal(bt.Cross[2], []uint32{1}) || len(bt.Cross[4]) != 0 {
		t.Fatalf("cross %v", bt.Cross)
	}
	for v, b := range bt.VertBranch {
		if b != 0 {
			t.Fatalf("vertex %d left branch 0: %v", v, bt.VertBranch)
		}
	}

	// 0 → … → 5 plus 4-1: 4 keeps its son 5 and forks into 5 and 3 → 2
	bt = lineTree(t, 6, [2]uint32{4, 1})
	if !bt.PosaRotation(4, 1) {
		t.Fatalf("rotation refused")
	}
	b := bt.VertBranch
	if bt.Parent[4] != 1 || bt.Parent[3] != 4 || bt.Parent[5] != 4 || len(bt.Sons[4]) != 2 {
		t.Fatalf("parents %v, sons %v", bt.Parent, bt.Sons)
	}
	if b[4] != 0 || b[3] != b[2] || b[3] == 0 || b[5] == 0 || b[5] == b[3] {
		t.Fatalf("branches %v", b)
	}
	if bt.BranchHead[b[3]] != 3 || bt.BranchHead[b[5]] != 5 || bt.TailOf(3) != 2 {
		t.Fatalf("heads %v", bt.BranchHead)
	}

	// 0 → 1 → 2 plus 2-0: becomes 0 → 2 → 1
	bt = lineTree(t, 3, [2]uint32{2, 0})
	if !bt.SimpleRotation(2) || !slices.Equal(bt.ChainBetween(0, 1), []uint32{0, 2, 1}) {
		t.Fatalf("simple rotation: sons %v", bt.Sons)
	}
	if bt.SimpleRotation(2) {
		t.Fatalf("2 is now the root's son")
	}

	// 0 → 1 → {2 → 3, 4} plus 3-0: 1 forks in the middle of the stretch
	bt, err := CreateBfsTree(build(t, graph.MATRIX, 5, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {1, 4}}), 0, -1, true)
	if err != nil {
		t.Fatal(err)
	}
	bt.AddCross(3, 0)
	if bt.PosaRotation(3, 0) {
		t.Fatalf("rotated through a fork")
	}
}
