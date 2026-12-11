package bfs

import (
	"backend/lib/structures/graphs/graph"
	"slices"
	"testing"
)

func TestCreateBfsTree(t *testing.T) {
	// 0-1, 0-2, 1-3, 2-3, 3-4; vertex 5 is isolated.
	g, err := graph.NewEmpty(6, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range [][2]uint32{{0, 1}, {0, 2}, {1, 3}, {2, 3}, {3, 4}} {
		g.AddEdge(e[0], e[1], 1)
	}

	b, err := CreateBfsTree(g, 0, -1, false)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(b.Order, []uint32{0, 1, 2, 3, 4}) {
		t.Errorf("order %v", b.Order)
	}
	if b.Spanning() {
		t.Error("vertex 5 is unreachable, yet the tree is spanning")
	}
	wantParent := []uint32{NO_PARENT, 0, 0, 1, 3, NO_PARENT}
	if !slices.Equal(b.Parent, wantParent) {
		t.Errorf("parent %v, want %v", b.Parent, wantParent)
	}
	if !slices.Equal(b.Sons[0], []uint32{1, 2}) || !slices.Equal(b.Sons[1], []uint32{3}) {
		t.Errorf("sons %v", b.Sons)
	}
	if b.Depth[4] != 3 {
		t.Errorf("depth of 4 is %d, want 3", b.Depth[4])
	}
}

func TestBuildBadRoot(t *testing.T) {
	g, _ := graph.NewEmpty(3, graph.LIST)
	if _, err := CreateBfsTree(g, 3, -1, false); err == nil {
		t.Error("a root out of range should fail")
	}
}
