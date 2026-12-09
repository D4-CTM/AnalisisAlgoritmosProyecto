package dfs

import (
	"backend/lib/structures/graphs/graph"
	"slices"
	"testing"
)

var kinds = []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP}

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

// reachedWithout counts the vertices reachable from `from` in `g` without passing through `a` or `b`.
func reachedWithout(t *testing.T, g graph.Graph, from, a, b uint32) uint32 {
	t.Helper()
	seen := make([]bool, g.Vertices())
	seen[from], seen[a], seen[b] = true, true, true
	q := []uint32{from}
	for head := 0; head < len(q); head++ {
		ns, _, err := g.UnweightedNeighboors(q[head], -1)
		if err != nil {
			t.Fatal(err)
		}
		for x := range ns {
			if !seen[x] {
				seen[x] = true
				q = append(q, x)
			}
		}
	}
	return uint32(len(q))
}

// Neighbour order is ascending on matrix and bitmap graphs, so the tree and every value are fixed.
func TestLowValues(t *testing.T) {
	tests := []struct {
		name             string
		verts            uint32
		edges            [][2]uint32
		low1, low2, size []uint32
		branch           []uint32
		branchCount      uint32
	}{
		{
			name:  "path",
			verts: 4, edges: [][2]uint32{{0, 1}, {1, 2}, {2, 3}},
			low1: []uint32{0, 1, 2, 3}, low2: []uint32{1, 2, 3, 3}, size: []uint32{4, 3, 2, 1},
			branch: []uint32{0, 0, 0, 0}, branchCount: 1,
		},
		{
			name:  "cycle",
			verts: 5, edges: [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0}},
			low1: []uint32{0, 0, 0, 0, 0}, low2: []uint32{1, 1, 2, 3, 4}, size: []uint32{5, 4, 3, 2, 1},
			branch: []uint32{0, 0, 0, 0, 0}, branchCount: 1,
		},
		{
			name:  "star",
			verts: 4, edges: [][2]uint32{{0, 1}, {0, 2}, {0, 3}},
			low1: []uint32{0, 1, 2, 3}, low2: []uint32{1, 1, 2, 3}, size: []uint32{4, 1, 1, 1},
			branch: []uint32{0, 0, 1, 2}, branchCount: 3,
		},
	}

	for _, tc := range tests {
		for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
			d, err := RunDfs(build(t, kind, tc.verts, tc.edges), 0, -1)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(d.Num, d.Order) {
				t.Errorf("%s kind %d: Num %v, Order %v, want both 0..n-1", tc.name, kind, d.Num, d.Order)
			}
			if !slices.Equal(d.Low1, tc.low1) || !slices.Equal(d.Low2, tc.low2) {
				t.Errorf("%s kind %d: Low1 %v Low2 %v, want %v %v", tc.name, kind, d.Low1, d.Low2, tc.low1, tc.low2)
			}
			if !slices.Equal(d.Size, tc.size) {
				t.Errorf("%s kind %d: Size %v, want %v", tc.name, kind, d.Size, tc.size)
			}
			if !slices.Equal(d.Branch, tc.branch) || d.BranchCount != tc.branchCount {
				t.Errorf("%s kind %d: Branch %v (%d), want %v (%d)", tc.name, kind, d.Branch, d.BranchCount, tc.branch, tc.branchCount)
			}
		}
	}
}

// Hexagon u a1 a2 v b1 b2 with the chord a1-v: {u, v} = {0, 3} splits it into {a1, a2} and {b1, b2}.
// The list graph can change the tree, so the checks compare relations, not ids.
func TestHexagonCut(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {3, 4}, {4, 5}, {5, 0}}
	const n = 6

	for _, kind := range kinds {
		g := build(t, kind, n, edges)
		d, err := RunDfs(g, 0, -1)
		if err != nil {
			t.Fatal(err)
		}

		if uint32(len(d.Order)) != n || d.Size[0] != n {
			t.Fatalf("kind %d: reached %d, Size[root] %d, want %d", kind, len(d.Order), d.Size[0], n)
		}
		for v := range uint32(n) {
			if d.Order[d.Num[v]] != v {
				t.Errorf("kind %d: Order[Num[%d]] = %d", kind, v, d.Order[d.Num[v]])
			}
			_, deg, _ := g.UnweightedNeighboors(v, -1)
			if uint32(len(d.Adj[v])) != deg {
				t.Errorf("kind %d: Adj[%d] has %d neighbours, want %d", kind, v, len(d.Adj[v]), deg)
			}
			for _, x := range d.Adj[v] {
				if !g.HasNeighboor(v, x) {
					t.Errorf("kind %d: Adj[%d] holds %d, which isn't a neighbour", kind, v, x)
				}
			}
		}

		// Every edge is a tree edge or a back edge, exactly once
		tree, back := 0, 0
		for v := range uint32(n) {
			if v != d.Root {
				tree++
				if !g.HasNeighboor(v, d.Parent[v]) {
					t.Errorf("kind %d: tree edge %d-%d isn't in the graph", kind, v, d.Parent[v])
				}
			}
			for _, x := range d.Back[v] {
				back++
				if d.Num[x] >= d.Num[v] || x == d.Parent[v] {
					t.Errorf("kind %d: back edge %d-%d doesn't go to an ancestor", kind, v, x)
				}
			}
		}
		if tree != n-1 || back != len(edges)-(n-1) {
			t.Errorf("kind %d: %d tree and %d back edges, want %d and %d", kind, tree, back, n-1, len(edges)-(n-1))
		}

		// Every son whose low values say "only one exit above the parent" is really cut off by that pair
		found := false
		for b := range uint32(n) {
			for _, r := range d.Sons[b] {
				if !(d.Low1[r] < d.Num[b] && d.Low2[r] >= d.Num[b]) || n-d.Size[r]-2 == 0 {
					continue
				}
				a := d.Order[d.Low1[r]]
				if got := reachedWithout(t, g, r, a, b); got != d.Size[r] {
					t.Errorf("kind %d: {%d, %d} should cut off %d's subtree (%d vertices), reached %d", kind, a, b, r, d.Size[r], got)
				}
				if min(a, b) == 0 && max(a, b) == 3 {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("kind %d: the cut {0, 3} wasn't found", kind)
		}
	}
}

func TestDisconnected(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}}
	for _, kind := range kinds {
		d, err := RunDfs(build(t, kind, 6, edges), 0, -1)
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Order) != 3 {
			t.Errorf("kind %d: reached %d vertices, want 3", kind, len(d.Order))
		}
	}
}

func TestRunDfsErrors(t *testing.T) {
	for _, kind := range kinds {
		g := build(t, kind, 3, [][2]uint32{{0, 1}, {1, 2}})
		if _, err := RunDfs(g, 0, 1); err == nil {
			t.Errorf("kind %d: a degree-1 vertex with req 1 should fail", kind)
		}
		if _, err := RunDfs(g, 3, -1); err == nil {
			t.Errorf("kind %d: root out of range should fail", kind)
		}
	}
}

// checkTree fails unless `d` is a spanning tree of `g` hanging from its root, where only a first son can continue its parent's branch.
func checkTree(t *testing.T, g graph.Graph, d *DfsTree) {
	t.Helper()
	seen := make([]bool, g.Vertices())
	q := []uint32{d.Root}
	seen[d.Root] = true
	for head := 0; head < len(q); head++ {
		v := q[head]
		for i, s := range d.Sons[v] {
			if seen[s] || d.Parent[s] != v || !g.HasNeighboor(v, s) {
				t.Fatalf("bad tree edge %d-%d (Parent[%d] = %d)", v, s, s, d.Parent[s])
			}
			if i > 0 && d.Branch[s] == d.Branch[v] {
				t.Errorf("son #%d of %d is %d with branch %d, parent's branch %d", i, v, s, d.Branch[s], d.Branch[v])
			}
			seen[s] = true
			q = append(q, s)
		}
	}
	if uint32(len(q)) != g.Vertices() {
		t.Fatalf("the tree reaches %d of %d vertices", len(q), g.Vertices())
	}
}

// Every graph is a path 0-1-…, plus the edges a move uses, so the DFS builds the path itself on matrix and bitmap graphs.
func TestTryMove(t *testing.T) {
	tests := []struct {
		name                           string
		verts                          uint32
		extra                          [][2]uint32
		beg, end, targetBeg, targetEnd uint32
		parent                         []uint32
	}{
		{
			// 0 → 1 → 2 → 3 → 4, with 0 ~ 4 and 1 ~ 3: 3 is above 4, so the stretch is reversed
			name: "reversed", verts: 5, extra: [][2]uint32{{0, 4}, {1, 3}},
			beg: 0, end: 1, targetBeg: 4, targetEnd: 3,
			parent: []uint32{0, 3, 1, 4, 0}, // 0 → 4 → 3 → 1 → 2
		},
		{
			// 0 → 1 → 2 → 3 → 4, with 0 ~ 3 and 1 ~ 4: 3 is above 4, as inserted
			name: "in order", verts: 5, extra: [][2]uint32{{0, 3}, {1, 4}},
			beg: 0, end: 1, targetBeg: 3, targetEnd: 4,
			parent: []uint32{0, 4, 1, 0, 3}, // 0 → 3 → 4 → 1 → 2
		},
		{
			// As "reversed", with 5 below the stretch: it stays on 4, in a new branch
			name: "rest", verts: 6, extra: [][2]uint32{{0, 4}, {1, 3}},
			beg: 0, end: 1, targetBeg: 4, targetEnd: 3,
			parent: []uint32{0, 3, 1, 4, 0, 4}, // 0 → 4 → 3 → 1 → 2, and 4 → 5
		},
	}

	for _, tc := range tests {
		for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
			edges := tc.extra
			for v := range tc.verts - 1 {
				edges = append(edges, [2]uint32{v, v + 1})
			}
			g := build(t, kind, tc.verts, edges)
			d, err := RunDfs(g, 0, -1)
			if err != nil {
				t.Fatal(err)
			}

			if got := d.TryMove(tc.beg, tc.end, tc.targetBeg, tc.targetEnd); got != tc.beg {
				t.Fatalf("%s kind %d: TryMove refused", tc.name, kind)
			}
			if !slices.Equal(d.Parent, tc.parent) {
				t.Errorf("%s kind %d: Parent %v, want %v", tc.name, kind, d.Parent, tc.parent)
			}
			checkTree(t, g, d)
		}
	}
}

func TestTryMoveRefuses(t *testing.T) {
	// 0 → 1 → 2 → 3 → 4, with 1 ~ 3 and 2 ~ 4
	line := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {1, 3}, {2, 4}}
	// 0 → 1 → 2, with 1 → 3 as a second son (its own branch) and 0 ~ 2
	fork := [][2]uint32{{0, 1}, {1, 2}, {1, 3}, {0, 2}}
	tests := []struct {
		name                           string
		edges                          [][2]uint32
		beg, end, targetBeg, targetEnd uint32
	}{
		{"stretch above beg", line, 3, 4, 1, 2},
		{"end isn't beg's son", line, 0, 2, 3, 4},
		{"target is end", line, 1, 2, 2, 3},
		{"targets in different branches", fork, 0, 1, 2, 3},
	}

	for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
		for _, tc := range tests {
			d, err := RunDfs(build(t, kind, 5, tc.edges), 0, -1)
			if err != nil {
				t.Fatal(err)
			}
			parent := slices.Clone(d.Parent)

			if got := d.TryMove(tc.beg, tc.end, tc.targetBeg, tc.targetEnd); got != tc.end {
				t.Errorf("%s kind %d: TryMove moved", tc.name, kind)
			}
			if !slices.Equal(d.Parent, parent) {
				t.Errorf("%s kind %d: Parent changed to %v", tc.name, kind, d.Parent)
			}
		}
	}
}

func TestRotate(t *testing.T) {
	// 0 → 1 → 2 → 3 → 4, with 2 → 5 as a second son
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {2, 5}}
	d, err := RunDfs(build(t, graph.MATRIX, 6, edges), 0, -1)
	if err != nil {
		t.Fatal(err)
	}

	d.rotate(3, 1) // 1 → 2 → 3 becomes 3 → 2 → 1
	if d.Parent[2] != 3 || d.Parent[1] != 2 {
		t.Errorf("Parent %v, want 2's parent 3 and 1's parent 2", d.Parent)
	}
	if !slices.Equal(d.Sons[3], []uint32{2, 4}) || !slices.Equal(d.Sons[2], []uint32{1, 5}) || len(d.Sons[1]) != 0 {
		t.Errorf("Sons 3 %v, 2 %v, 1 %v; want [2 4], [1 5], []", d.Sons[3], d.Sons[2], d.Sons[1])
	}
}

// 0 → 1 → 2 → 3 with 3 ~ 1, and 2 → 4 → 5 as a side branch with 5 ~ 2.
// Rotating on 1 makes 2 the tail, and then the side branch can hang under it.
func TestRotateTailThenHang(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 1}, {2, 4}, {4, 5}, {5, 2}}
	tests := []struct {
		name   string
		x      uint32
		parent []uint32
	}{
		{"down from x", 4, []uint32{0, 0, 3, 1, 2, 4}},          // 0 → 1 → 3 → 2 → 4 → 5
		{"up from a branch end", 5, []uint32{0, 0, 3, 1, 5, 2}}, // 0 → 1 → 3 → 2 → 5 → 4
	}

	for _, tc := range tests {
		for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
			g := build(t, kind, 6, edges)
			d, err := RunDfs(g, 0, -1)
			if err != nil {
				t.Fatal(err)
			}

			if tail, ok := d.RotateTail(1); !ok || tail != 2 {
				t.Fatalf("%s kind %d: RotateTail(1) = %d, %v; want 2, true", tc.name, kind, tail, ok)
			}
			checkTree(t, g, d)

			if !d.Hang(2, tc.x) {
				t.Fatalf("%s kind %d: Hang(2, %d) refused", tc.name, kind, tc.x)
			}
			if !slices.Equal(d.Parent, tc.parent) {
				t.Errorf("%s kind %d: Parent %v, want %v", tc.name, kind, d.Parent, tc.parent)
			}
			for v := range uint32(6) {
				if d.Branch[v] != d.Branch[0] {
					t.Errorf("%s kind %d: %d isn't on the line (branch %d)", tc.name, kind, v, d.Branch[v])
				}
			}
			checkTree(t, g, d)

			if d.Hang(5, 0) {
				t.Errorf("%s kind %d: Hang under the root's line onto the root itself should be refused", tc.name, kind)
			}
		}
	}
}
