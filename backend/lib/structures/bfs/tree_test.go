package bfs

import (
	"backend/lib/structures/graphs/graph"
	"testing"
)

func build(t *testing.T, kind graph.GraphType, verts uint32, edges [][2]uint32) graph.Graph {
	t.Helper()
	g, err := graph.NewEmpty(verts, kind)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edges {
		if !g.AddEdge(e[0], e[1], 1) {
			t.Fatalf("edge %v rejected", e)
		}
	}
	return g
}

// Sibling order depends on neighbor iteration (maps in the list graph), so the checks compare relations, not IDs.
func TestBranchesRootFork(t *testing.T) {
	//        0
	//       / \
	//      1   2
	//      |   |
	//      3   6
	//     / \
	//    4   5      cross edge 3-6 (same depth, so it can never change the tree)
	edges := [][2]uint32{{0, 1}, {0, 2}, {1, 3}, {3, 4}, {3, 5}, {2, 6}, {3, 6}}

	for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
		bt, err := CreateBfsTree(build(t, kind, 7, edges), 0, -1, true)
		if err != nil {
			t.Fatal(err)
		}
		b := bt.VertBranch

		if b[0] != 0 || bt.Branches() != 5 {
			t.Fatalf("kind %d: root branch %d, branches %d; want 0 and 5", kind, b[0], bt.Branches())
		}
		// Root forks: 1 and 2 start top-level branches.
		if b[1] == b[2] || b[1] == 0 || b[2] == 0 {
			t.Fatalf("kind %d: sons of the root share a branch: %v", kind, b)
		}
		for _, v := range []uint32{1, 2} {
			if bt.BranchParent[b[v]] != 0 || bt.BranchTop[b[v]] != b[v] {
				t.Fatalf("kind %d: vertex %d: parent %d top %d", kind, v, bt.BranchParent[b[v]], bt.BranchTop[b[v]])
			}
		}
		// Only sons inherit.
		if b[3] != b[1] || b[6] != b[2] {
			t.Fatalf("kind %d: only sons didn't inherit their parent's branch: %v", kind, b)
		}
		// 3 forks inside top branch b[1].
		if b[4] == b[5] || b[4] == b[3] || b[5] == b[3] {
			t.Fatalf("kind %d: sons of 3 should start their own branches: %v", kind, b)
		}
		for _, v := range []uint32{4, 5} {
			if bt.BranchParent[b[v]] != b[3] || bt.BranchTop[b[v]] != b[1] {
				t.Fatalf("kind %d: vertex %d: parent %d top %d", kind, v, bt.BranchParent[b[v]], bt.BranchTop[b[v]])
			}
		}
	}
}

func TestBranchesRootChain(t *testing.T) {
	// 0 - 1 - {2, 3}: the root has an only son, so the first fork happens at 1 and its branches are the top ones.
	edges := [][2]uint32{{0, 1}, {1, 2}, {1, 3}}

	for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
		bt, err := CreateBfsTree(build(t, kind, 4, edges), 0, -1, true)
		if err != nil {
			t.Fatal(err)
		}
		b := bt.VertBranch

		if b[1] != 0 || bt.Branches() != 3 || b[2] == b[3] {
			t.Fatalf("kind %d: branches %v, count %d", kind, b, bt.Branches())
		}
		for _, v := range []uint32{2, 3} {
			if bt.BranchParent[b[v]] != 0 || bt.BranchTop[b[v]] != b[v] {
				t.Fatalf("kind %d: vertex %d: parent %d top %d", kind, v, bt.BranchParent[b[v]], bt.BranchTop[b[v]])
			}
		}
	}
}
