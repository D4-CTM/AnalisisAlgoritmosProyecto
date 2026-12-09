package dfs

import (
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"math/rand/v2"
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

func TestCutVertex(t *testing.T) {
	tests := []struct {
		name  string
		verts uint32
		edges [][2]uint32
		cut   bool
	}{
		{"cycle", 5, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0}}, false},
		{"hexagon with a chord", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {3, 4}, {4, 5}, {5, 0}}, false},
		{"bowtie at the root", 5, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {0, 3}, {3, 4}, {4, 0}}, true},
		{"bowtie below the root", 5, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {2, 3}, {3, 4}, {4, 2}}, true},
		{"triangles joined by an edge", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}, {2, 3}}, true},
	}

	for _, tc := range tests {
		for _, kind := range kinds {
			g := build(t, kind, tc.verts, tc.edges)
			d, err := RunDfs(g, 0, -1)
			if err != nil {
				t.Fatal(err)
			}
			c, ok := d.CutVertex()
			if ok != tc.cut {
				t.Errorf("%s kind %d: CutVertex = %d, %v; want a cut %v", tc.name, kind, c, ok, tc.cut)
			}
			if ok && reachedWithout(t, g, (c+1)%tc.verts, c, c) == tc.verts-1 {
				t.Errorf("%s kind %d: removing %d leaves the graph connected", tc.name, kind, c)
			}
		}
	}
}

// On random connected graphs, CutVertex finds a cut exactly when removing some vertex disconnects the graph.
func TestCutVertexRandom(t *testing.T) {
	for i := range 500 {
		n := uint32(3 + i%12)
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(n))), n*(n-1)/2), graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}
		d, err := RunDfs(g, uint32(rand.IntN(int(n))), -1)
		if err != nil {
			t.Fatal(err)
		}
		if uint32(len(d.Order)) < n {
			continue
		}

		want := false
		for v := range n {
			if reachedWithout(t, g, (v+1)%n, v, v) < n-1 {
				want = true
			}
		}
		c, ok := d.CutVertex()
		if ok != want {
			t.Fatalf("graph %d (n = %d): CutVertex = %d, %v; want a cut %v", i, n, c, ok, want)
		}
		if ok && reachedWithout(t, g, (c+1)%n, c, c) == n-1 {
			t.Fatalf("graph %d (n = %d): removing %d leaves the graph connected", i, n, c)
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

// 0 → 1 → 2 → 3 with 3 ~ 1, and 2 → 4 → 5 as a side branch: the line is 0 1 2 3, then 0 1 3 2 after rotating on 1.
func TestLine(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 1}, {2, 4}, {4, 5}, {5, 2}}
	off := OFF_LINE

	for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
		d, err := RunDfs(build(t, kind, 6, edges), 0, -1)
		if err != nil {
			t.Fatal(err)
		}

		line, pos := d.Line()
		if !slices.Equal(line, []uint32{0, 1, 2, 3}) || !slices.Equal(pos, []uint32{0, 1, 2, 3, off, off}) {
			t.Errorf("kind %d: Line = %v, %v; want [0 1 2 3], [0 1 2 3 off off]", kind, line, pos)
		}

		d.RotateTail(1)
		line, pos = d.Line()
		if !slices.Equal(line, []uint32{0, 1, 3, 2}) || !slices.Equal(pos, []uint32{0, 1, 3, 2, off, off}) {
			t.Errorf("kind %d: after rotating, Line = %v, %v; want [0 1 3 2], [0 1 3 2 off off]", kind, line, pos)
		}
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

// checkBranches fails unless every branch is one chain: no two chain heads share an id.
func checkBranches(t *testing.T, d *DfsTree) {
	t.Helper()
	heads := map[uint32]uint32{}
	for v := range uint32(len(d.Parent)) {
		if _, up := d.branchUp(v); up {
			continue
		}
		if h, ok := heads[d.Branch[v]]; ok {
			t.Errorf("branch %d has two heads, %d and %d", d.Branch[v], h, v)
		}
		heads[d.Branch[v]] = v
	}
}

// The DFS trees, on matrix and bitmap graphs:
//
//	hung:   0 → 1 → 2 → 3 → 4, and 2 → 6 → 5 with 5 ~ 1
//	middle: 0 → 1 → 2 → 3, and 2 → 4 → 5 → 6 with 5 ~ 1 and 5 ~ 2: 5 sits in the middle of its branch
//	tail:   0 → 1 → 2 → 3 with 3 ~ 1, and 2 → 4 with 4 ~ 1
var (
	hung   = [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {1, 5}, {5, 6}, {6, 2}}
	middle = [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {2, 4}, {4, 5}, {5, 6}, {1, 5}, {2, 5}}
	tail   = [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 1}, {2, 4}, {1, 4}}
)

func TestSplice(t *testing.T) {
	tests := []struct {
		name  string
		verts uint32
		edges [][2]uint32
		path  []uint32
		line  []uint32
	}{
		{"piece hung off the line", 7, hung, []uint32{1, 5, 6, 2}, []uint32{0, 1, 5, 6, 2, 3, 4}},
		{"piece from the middle of a branch", 7, middle, []uint32{1, 5, 2}, []uint32{0, 1, 5, 2, 3}},
		{"reaches the tail, ends off it", 5, tail, []uint32{1, 3, 2, 4}, []uint32{0, 1, 3, 2, 4}},
	}

	for _, tc := range tests {
		for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
			g := build(t, kind, tc.verts, tc.edges)
			d, err := RunDfs(g, 0, -1)
			if err != nil {
				t.Fatal(err)
			}

			if !d.Splice(tc.path) {
				t.Fatalf("%s kind %d: Splice(%v) refused", tc.name, kind, tc.path)
			}
			if line, _ := d.Line(); !slices.Equal(line, tc.line) {
				t.Errorf("%s kind %d: line %v, want %v", tc.name, kind, line, tc.line)
			}
			checkTree(t, g, d)
			checkBranches(t, d)
		}
	}
}

func TestSpliceRefuses(t *testing.T) {
	tests := []struct {
		name  string
		edges [][2]uint32
		path  []uint32
	}{
		{"starts off the line", hung, []uint32{5, 6, 2}},
		{"starts below a later line vertex", hung, []uint32{2, 6, 5, 1}},
		{"skips a line vertex", tail, []uint32{1, 3}},
		{"ends off the line before the tail", hung, []uint32{1, 5, 6}},
		{"steps along a non-edge", hung, []uint32{1, 6, 5, 2}},
		{"repeats a vertex", hung, []uint32{1, 5, 6, 5}},
		{"single vertex", hung, []uint32{1}},
	}

	for _, tc := range tests {
		for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
			d, err := RunDfs(build(t, kind, 7, tc.edges), 0, -1)
			if err != nil {
				t.Fatal(err)
			}
			parent, branch := slices.Clone(d.Parent), slices.Clone(d.Branch)

			if d.Splice(tc.path) {
				t.Errorf("%s kind %d: Splice(%v) should refuse", tc.name, kind, tc.path)
			}
			if !slices.Equal(d.Parent, parent) || !slices.Equal(d.Branch, branch) {
				t.Errorf("%s kind %d: the tree changed", tc.name, kind)
			}
		}
	}
}

// On random connected graphs with no cut vertex, every pair CutPair returns disconnects the graph.
// The hexagon with a chord always has one.
func TestCutPair(t *testing.T) {
	hexagon := build(t, graph.BIT_MAP, 6, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {3, 4}, {4, 5}, {5, 0}})
	d, err := RunDfs(hexagon, 0, -1)
	if err != nil {
		t.Fatal(err)
	}
	if a, b, ok := d.CutPair(); !ok || min(a, b) != 0 || max(a, b) != 3 {
		t.Errorf("hexagon: CutPair = %d, %d, %v; want {0, 3}", a, b, ok)
	}

	pairs := 0
	for i := range 1000 {
		n := uint32(5 + i%12)
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(n))), n*(n-1)/2), graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}
		d, err := RunDfs(g, uint32(rand.IntN(int(n))), -1)
		if err != nil {
			t.Fatal(err)
		}
		if _, cut := d.CutVertex(); cut || uint32(len(d.Order)) < n {
			continue
		}

		a, b, ok := d.CutPair()
		if !ok {
			continue
		}
		pairs++
		if a == b {
			t.Fatalf("graph %d: CutPair gave %d twice", i, a)
		}
		for v := range n {
			if v == a || v == b {
				continue
			}
			if reached := reachedWithout(t, g, v, a, b); reached == n-2 {
				t.Fatalf("graph %d (n = %d): removing {%d, %d} leaves the graph connected", i, n, a, b)
			}
			break
		}
	}
	t.Logf("%d graphs had a cut pair", pairs)
}

// 0 ~ 1, 0 ~ 2, 1 ~ 3, 1 ~ 4, 2 ~ 3, 3 ~ 4: once 0 is visited, 1 has 2 unvisited neighbours and 2 has 1, so Warnsdorff
// goes to 2 first, where the default order goes to 1.
func TestWarnsdorffOrder(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {0, 2}, {1, 3}, {1, 4}, {2, 3}, {3, 4}}
	for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
		g := build(t, kind, 5, edges)
		d, err := RunWarnsdorff(g, 0, -1)
		if err != nil {
			t.Fatal(err)
		}
		if d.Sons[0][0] != 2 {
			t.Errorf("kind %d: Warnsdorff's first son of 0 is %d, want 2", kind, d.Sons[0][0])
		}
		checkTree(t, g, d)

		d, err = RunDfs(g, 0, -1)
		if err != nil {
			t.Fatal(err)
		}
		if d.Sons[0][0] != 1 {
			t.Errorf("kind %d: the default first son of 0 is %d, want 1", kind, d.Sons[0][0])
		}
	}
}

// On random graphs, the Warnsdorff tree is a spanning tree with consistent numbers, and the cuts its low values give
// are real: CutVertex finds one exactly when some vertex disconnects the graph, and every CutPair disconnects it.
func TestWarnsdorffRandom(t *testing.T) {
	lineW, lineD := 0, 0
	for i := range 1000 {
		n := uint32(5 + i%14)
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(n))), n*(n-1)/2), graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}
		root := uint32(rand.IntN(int(n)))
		d, err := RunWarnsdorff(g, root, -1)
		if err != nil {
			t.Fatal(err)
		}
		if uint32(len(d.Order)) < n {
			continue
		}
		checkTree(t, g, d)
		for v := range n {
			if d.Order[d.Num[v]] != v {
				t.Fatalf("graph %d: Order[Num[%d]] = %d", i, v, d.Order[d.Num[v]])
			}
		}

		want := false
		for v := range n {
			if reachedWithout(t, g, (v+1)%n, v, v) < n-1 {
				want = true
			}
		}
		if c, ok := d.CutVertex(); ok != want {
			t.Fatalf("graph %d (n = %d): CutVertex = %d, %v; want a cut %v", i, n, c, ok, want)
		}
		if a, b, ok := d.CutPair(); ok && !want {
			for v := range n {
				if v != a && v != b {
					if reachedWithout(t, g, v, a, b) == n-2 {
						t.Fatalf("graph %d (n = %d): removing {%d, %d} leaves the graph connected", i, n, a, b)
					}
					break
				}
			}
		}

		line, _ := d.Line()
		lineW += len(line)
		dd, err := RunDfs(g, root, -1)
		if err != nil {
			t.Fatal(err)
		}
		line, _ = dd.Line()
		lineD += len(line)
	}
	t.Logf("line vertices over all graphs: Warnsdorff %d, default %d", lineW, lineD)
}
