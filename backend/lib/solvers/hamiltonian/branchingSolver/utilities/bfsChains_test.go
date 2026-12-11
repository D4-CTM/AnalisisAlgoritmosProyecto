package utilities

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"slices"
	"testing"
)

// treeOf builds the BFS tree of the graph with n vertices and the given edges, from root 0.
func treeOf(t *testing.T, n uint32, edges [][2]uint32) *bfs.BfsTree {
	t.Helper()
	g, err := graph.NewEmpty(n, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edges {
		g.AddEdge(e[0], e[1], 1)
	}

	b, err := bfs.CreateBfsTree(g, 0, -1, false)
	if err != nil {
		t.Fatal(err)
	}

	return b
}

// Root 0 with sons 1, 2, 3; 1 continues to 4 and 5, 2 to 6; vertex 7 is unreachable.
var forkEdges = [][2]uint32{{0, 1}, {0, 2}, {0, 3}, {1, 4}, {4, 5}, {2, 6}}

func TestHeights(t *testing.T) {
	got := Heights(treeOf(t, 8, forkEdges))
	want := []uint32{4, 3, 2, 1, 2, 1, 1, 0}
	if !slices.Equal(got, want) {
		t.Errorf("heights %v, want %v", got, want)
	}
}

func TestLineAndChains(t *testing.T) {
	line, chains := LineAndChains(treeOf(t, 8, forkEdges))

	if want := []uint32{5, 4, 1, 0, 2, 6}; !slices.Equal(line, want) {
		t.Errorf("line %v, want %v", line, want)
	}
	if len(chains) != 2 || !slices.Equal(chains[0], []uint32{3}) || !slices.Equal(chains[1], []uint32{7}) {
		t.Errorf("chains %v, want [[3] [7]]", chains)
	}
}

func TestChainsFollowDeepestSon(t *testing.T) {
	// The root's line takes 1-3-5 and 2-4; 3 also has the son 6, which has the son 7: 6-7 is a chain of its own.
	edges := [][2]uint32{{0, 1}, {0, 2}, {1, 3}, {2, 4}, {3, 5}, {3, 6}, {6, 7}, {5, 8}}
	line, chains := LineAndChains(treeOf(t, 9, edges))

	if want := []uint32{8, 5, 3, 1, 0, 2, 4}; !slices.Equal(line, want) {
		t.Errorf("line %v, want %v", line, want)
	}
	if len(chains) != 1 || !slices.Equal(chains[0], []uint32{6, 7}) {
		t.Errorf("chains %v, want [[6 7]]", chains)
	}
}
