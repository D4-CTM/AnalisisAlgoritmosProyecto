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
}
