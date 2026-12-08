package branchpruner

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"math/rand/v2"
	"slices"
	"testing"
)

// V1 finds tugOfWar's cycle from every root, 0 and 8 included.
func TestV1TugOfWar(t *testing.T) {
	g := parse(t, TUG_OF_WAR)

	for root := range g.Vertices() {
		ok, err := FinalV1(context.Background(), g, root, true)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Errorf("root %d: no cycle found", root)
		}
	}
}

// A cancelled context stops `repair` before its first try.
func TestRepairCancelled(t *testing.T) {
	b, err := bfs.CreateBfsTree(parse(t, TUG_OF_WAR), 0, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := prune(context.Background(), b, 0); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := repair(ctx, b, 0); err != context.Canceled {
		t.Errorf("got %v, want context.Canceled", err)
	}
}

// The answer shouldn't depend on the root: on every Hamiltonian graph, every root is tried, and V1 must find the
// cycle from all of them. `prune`'s misses alone are only counted. The seed is fixed, so the graphs repeat.
func TestV1EveryRoot(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	graphs, missPrune, missV1 := 0, 0, 0

	for i := range 3000 {
		g := testGraph(t, r, i, graph.BIT_MAP)
		if ham, err := bruteforce.SolverV2(context.Background(), g); err != nil || !ham {
			continue
		}
		graphs++

		// V1 is prune then repair: one tree gives both answers
		var rootsPrune, rootsV1 []uint32
		for root := range g.Vertices() {
			b, err := bfs.CreateBfsTree(g, root, 1, true)
			if err != nil {
				t.Fatal(err)
			}
			if err := prune(context.Background(), b, root); err != nil {
				t.Fatal(err)
			}
			if !isCycle(b, root) {
				rootsPrune = append(rootsPrune, root)
			}
			if err := repair(context.Background(), b, root); err != nil {
				t.Fatal(err)
			}
			if !isCycle(b, root) {
				rootsV1 = append(rootsV1, root)
			}
		}

		if len(rootsPrune) > 0 {
			missPrune++
		}
		if len(rootsV1) > 0 {
			missV1++
			t.Errorf("graph %d: %v misses from roots %v (prune alone: %v)", i, g.Data(), rootsV1, rootsPrune)
		}
	}

	t.Logf("graphs missed from some root: prune alone %d, V1 %d, of %d Hamiltonian graphs", missPrune, missV1, graphs)
}

// On the line 0 - 1 - 2 - 3 - 4 rooted at 2, the halves 2 → 1 → 0 and 2 → 3 → 4 swap tails.
func TestSwapTails(t *testing.T) {
	g := parse(t, PATH_5)

	tests := []struct {
		cross    [][2]uint32
		u, q     uint32
		moved    bool
		want     []uint32
		detached []uint32
	}{
		{[][2]uint32{{0, 3}, {1, 4}}, 0, 3, true, []uint32{4, 1, 2, 3, 0}, []uint32{}},
		{[][2]uint32{{0, 3}}, 0, 3, true, []uint32{1, 2, 3, 0}, []uint32{4}},           // 1 isn't adjacent to 4: 4 is left as a piece
		{nil, 0, 4, false, []uint32{0, 1, 2, 3, 4}, []uint32{}},                        // 0 isn't adjacent to 4
		{[][2]uint32{{0, 2}}, 0, 2, false, []uint32{0, 1, 2, 3, 4}, []uint32{}},        // 2 is the root
		{[][2]uint32{{1, 3}, {2, 4}}, 1, 3, true, []uint32{0, 1, 3, 2, 4}, []uint32{}}, // 1's father is the root
	}

	for _, tt := range tests {
		b, err := bfs.CreateBfsTree(g, 2, -1, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range tt.cross {
			b.AddCross(e[0], e[1])
		}

		if moved := swapTails(b, tt.u, tt.q); moved != tt.moved {
			t.Errorf("swapTails(%d, %d) = %v, want %v", tt.u, tt.q, moved, tt.moved)
		}
		if got := line(b, 2); !slices.Equal(got, tt.want) {
			t.Errorf("swapTails(%d, %d): line %v, want %v", tt.u, tt.q, got, tt.want)
		}
		if got := b.Detached(); !slices.Equal(got, tt.detached) {
			t.Errorf("swapTails(%d, %d): pieces %v, want %v", tt.u, tt.q, got, tt.detached)
		}
	}
}

func TestNoCycleForced(t *testing.T) {
	tests := []struct {
		name, data string
		want       bool
	}{
		{"cycle", "[18,5,10,20,9]", false},
		{"k4", "[14,13,11,7]", false},
		{"k2,3", "[28,28,3,3,3]", true},             // 0 gets 3 forced edges
		{"bowtie", "[30,5,3,17,9]", true},           // 0 gets 4 forced edges
		{"twoTriangles", "[6,5,11,52,40,24]", true}, // 0 - 1 - 2 is forced into a cycle of 3
	}

	for _, tt := range tests {
		b, err := bfs.CreateBfsTree(parse(t, tt.data), 0, 1, true)
		if err != nil {
			t.Fatal(err)
		}

		if got := noCycleForced(b); got != tt.want {
			t.Errorf("%s: noCycleForced = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// The forced edges only rule out graphs without a cycle: brute force agrees on every one they rule out.
func TestNoCycleForcedIsSound(t *testing.T) {
	r := unseeded()
	for i := range 3000 {
		g := testGraph(t, r, 2*i+1, graph.BIT_MAP) // odd: random graphs
		b, err := bfs.CreateBfsTree(g, 0, 1, true)
		if err != nil {
			continue
		}

		if noCycleForced(b) {
			if ham, _ := bruteforce.SolverV2(context.Background(), g); ham {
				t.Fatalf("graph %d: %v has a cycle, but the forced edges ruled it out", i, g.Data())
			}
		}
	}
}

// On the line 0 - 1 - 2 - 3 - 4 plus the cross edges `cross`, closeLine rotates the ends until they're adjacent and
// leaves the tree on that line, with the line's edges out of Cross and every other edge in it.
func TestCloseLine(t *testing.T) {
	g := parse(t, PATH_5)

	tests := []struct {
		root  uint32
		cross [][2]uint32
		found bool
		want  []uint32
	}{
		{2, [][2]uint32{{4, 1}, {0, 2}}, true, []uint32{1, 0, 2, 3, 4}}, // end 0 on pivot 2 comes first, and closes by 4-1
		{0, [][2]uint32{{0, 3}, {2, 4}}, true, []uint32{3, 4, 2, 1, 0}}, // the root is an end, before and after
		{2, nil, false, []uint32{0, 1, 2, 3, 4}},                        // no rotation: the line stays
	}

	for _, tt := range tests {
		b, err := bfs.CreateBfsTree(g, tt.root, -1, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range tt.cross {
			b.AddCross(e[0], e[1])
		}

		found, err := closeLine(context.Background(), b, tt.root, map[uint64]struct{}{})
		if err != nil {
			t.Fatal(err)
		}
		got := line(b, tt.root)
		if found != tt.found || !slices.Equal(got, tt.want) {
			t.Errorf("root %d, cross %v: found %v, line %v; want %v, %v", tt.root, tt.cross, found, got, tt.found, tt.want)
			continue
		}
		if found && !isCycle(b, tt.root) {
			t.Errorf("root %d, cross %v: line %v isn't a cycle", tt.root, tt.cross, got)
		}

		// The edges of the line aren't cross edges; the rest of the graph's edges are, once on each end
		crossEnds := 0
		for v := range b.VertCount {
			crossEnds += len(b.Cross[v])
		}
		for i := 1; i < len(got); i++ {
			if slices.Contains(b.Cross[got[i-1]], got[i]) {
				t.Errorf("root %d, cross %v: line edge %d-%d is still a cross edge", tt.root, tt.cross, got[i-1], got[i])
			}
		}
		if crossEnds != 2*len(tt.cross) {
			t.Errorf("root %d, cross %v: %d cross edge ends, want %d", tt.root, tt.cross, crossEnds, 2*len(tt.cross))
		}
	}
}

// A cancelled context stops closeLine before it expands a line.
func TestCloseLineCancelled(t *testing.T) {
	b, err := bfs.CreateBfsTree(parse(t, PATH_5), 2, -1, true)
	if err != nil {
		t.Fatal(err)
	}
	b.AddCross(4, 1)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := closeLine(ctx, b, 2, nil); err != context.Canceled {
		t.Fatalf("closeLine on a cancelled context: %v, want context.Canceled", err)
	}
}

// When every vertex has two forced edges, forcedCycle walks them from the root; otherwise it gives nil.
func TestForcedCycle(t *testing.T) {
	tests := []struct {
		name, data string
		want       []uint32
	}{
		{"cycle", "[18,5,10,20,9]", []uint32{0, 1, 2, 3, 4}},  // 0 - 1 - 2 - 3 - 4 - 0
		{"square+chord", "[14,5,11,5]", []uint32{0, 1, 2, 3}}, // 1 and 3 force all four sides; 0-2 is unusable
		{"k4", "[14,13,11,7]", nil},
	}

	for _, tt := range tests {
		b, err := bfs.CreateBfsTree(parse(t, tt.data), 0, 1, true)
		if err != nil {
			t.Fatal(err)
		}

		forced, _, ok := forcedEdges(b)
		if !ok {
			t.Fatalf("%s: the forced edges ruled the cycle out", tt.name)
		}
		got := forcedCycle(forced, 0)
		if len(got) > 0 && got[1] != tt.want[1] {
			slices.Reverse(got[1:])
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: forcedCycle = %v, want %v (either way round)", tt.name, got, tt.want)
		}
	}
}
