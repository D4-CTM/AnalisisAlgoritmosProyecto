package bfs

import (
	"backend/lib/structures/graphs/graph"
	"slices"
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
			if bt.BranchParent[b[v]] != 0 || bt.BranchHead[b[v]] != v {
				t.Fatalf("kind %d: vertex %d: parent %d head %d", kind, v, bt.BranchParent[b[v]], bt.BranchHead[b[v]])
			}
		}
		// Only sons inherit.
		if b[3] != b[1] || b[6] != b[2] {
			t.Fatalf("kind %d: only sons didn't inherit their parent's branch: %v", kind, b)
		}
		// 3 forks inside branch b[1].
		if b[4] == b[5] || b[4] == b[3] || b[5] == b[3] {
			t.Fatalf("kind %d: sons of 3 should start their own branches: %v", kind, b)
		}
		for _, v := range []uint32{4, 5} {
			if bt.BranchParent[b[v]] != b[3] || bt.BranchHead[b[v]] != v {
				t.Fatalf("kind %d: vertex %d: parent %d head %d", kind, v, bt.BranchParent[b[v]], bt.BranchHead[b[v]])
			}
		}
	}
}

func TestBranchesRootChain(t *testing.T) {
	// 0 - 1 - {2, 3}: the root has an only son, so branch 0 is 0—1 and the first fork happens at 1.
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
			if bt.BranchParent[b[v]] != 0 || bt.BranchHead[b[v]] != v {
				t.Fatalf("kind %d: vertex %d: parent %d head %d", kind, v, bt.BranchParent[b[v]], bt.BranchHead[b[v]])
			}
		}
	}
}

func TestBranchTailAndIterator(t *testing.T) {
	//      1          root 1: vertex 0 isn't the root, and branch 1 (0—3—4) ends deeper than branch 2 (2),
	//     / \         so tails are found out of branch order.
	//    0   2
	//    |
	//    3
	//    |
	//    4
	edges := [][2]uint32{{1, 0}, {1, 2}, {0, 3}, {3, 4}}

	for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
		bt, err := CreateBfsTree(build(t, kind, 5, edges), 1, -1, true)
		if err != nil {
			t.Fatal(err)
		}
		b := bt.VertBranch

		if len(bt.BranchTail) != int(bt.Branches()) {
			t.Fatalf("kind %d: %d tails for %d branches", kind, len(bt.BranchTail), bt.Branches())
		}
		if bt.BranchTail[0] != 1 || bt.BranchTail[b[0]] != 4 || bt.BranchTail[b[2]] != 2 {
			t.Fatalf("kind %d: tails %v, branches %v", kind, bt.BranchTail, b)
		}

		for _, c := range []struct {
			from uint32
			want []uint32
		}{
			{0, []uint32{0, 3, 4}}, // vertex 0 must not be skipped
			{3, []uint32{3, 4}},    // starts at v, not at the branch head
			{2, []uint32{2}},       // a leaf branch
			{1, []uint32{1}},       // the root forks right away
		} {
			cur := c.from
			it, err := bt.ChainFrom(&cur)
			if err != nil {
				t.Fatal(err)
			}
			got := slices.Collect(it)
			if !slices.Equal(got, c.want) {
				t.Fatalf("kind %d: ChainFrom(%d) = %v, want %v", kind, c.from, got, c.want)
			}
			if got[len(got)-1] != bt.BranchTail[b[c.from]] {
				t.Fatalf("kind %d: iterator from %d ended at %d, BranchTail says %d", kind, c.from, got[len(got)-1], bt.BranchTail[b[c.from]])
			}
			if cur != got[len(got)-1] {
				t.Fatalf("kind %d: iterator from %d left the cursor at %d, want the last yielded vertex %d", kind, c.from, cur, got[len(got)-1])
			}
		}

		out := uint32(5)
		if _, err := bt.ChainFrom(&out); err == nil {
			t.Fatalf("kind %d: out of range vertex accepted", kind)
		}
	}
}

func TestAdjacencyEdgesAndFamily(t *testing.T) {
	//        0
	//       / \
	//      1   2
	//      |   |
	//      3 - 6      cross edge 3-6
	//     / \
	//    4   5
	edges := [][2]uint32{{0, 1}, {0, 2}, {1, 3}, {3, 4}, {3, 5}, {2, 6}, {3, 6}}

	for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
		bt, err := CreateBfsTree(build(t, kind, 7, edges), 0, -1, true)
		if err != nil {
			t.Fatal(err)
		}

		// The only cross edge, stored on both ends.
		for v, cross := range bt.Cross {
			want := map[int][]uint32{3: {6}, 6: {3}}[v]
			if !slices.Equal(cross, want) {
				t.Fatalf("kind %d: Cross[%d] = %v, want %v", kind, v, cross, want)
			}
		}

		for _, c := range []struct {
			v    uint32
			want []uint32
		}{
			{3, []uint32{4, 5, 6}}, // its fork sons and the cross edge; 1 shares its branch
			{6, []uint32{3}},       // only the cross edge; 2 shares its branch
			{1, []uint32{0}},       // first vertex of its branch: the edge up to the fork
			{0, []uint32{1, 2}},    // the root forks
			{4, []uint32{3}},       // a leaf branch's edge up to its fork
		} {
			it, err := bt.OtherBranchNeighbours(c.v)
			if err != nil {
				t.Fatal(err)
			}
			got := slices.Sorted(it)
			if !slices.Equal(got, c.want) {
				t.Fatalf("kind %d: OtherBranchNeighbours(%d) = %v, want %v", kind, c.v, got, c.want)
			}
		}
		if _, err := bt.OtherBranchNeighbours(7); err == nil {
			t.Fatalf("kind %d: out of range vertex accepted", kind)
		}

		none := ^uint32(0)
		for _, c := range []struct{ v, parent, son uint32 }{
			{0, none, none}, // root, and it forks
			{1, none, 3},    // first of its branch
			{3, 1, none},    // tail of its branch (fork)
			{2, none, 6},
			{6, 2, none}, // leaf
			{4, none, none},
		} {
			fam, err := bt.FamilyOf(c.v)
			if err != nil {
				t.Fatal(err)
			}
			p, ok := fam.Parent.Get()
			if !ok {
				p = none
			}
			s, ok := fam.Son.Get()
			if !ok {
				s = none
			}
			if p != c.parent || s != c.son {
				t.Fatalf("kind %d: FamilyOf(%d) = parent %d son %d, want %d %d", kind, c.v, p, s, c.parent, c.son)
			}
		}
	}
}
