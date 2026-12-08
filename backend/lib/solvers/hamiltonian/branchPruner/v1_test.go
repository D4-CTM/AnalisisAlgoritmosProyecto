package branchpruner

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"bytes"
	"context"
	"math/rand/v2"
	"slices"
	"testing"
)

// tugOfWar has one Hamiltonian cycle. From roots 0 and 8, `prune` ends on a line rotations can't close.
const TUG_OF_WAR = "[280,1568,1040,33,133,10,768,2320,193,2114,6,640]"

// The line 0 - 1 - 2 - 3 - 4.
const PATH_5 = "[2,5,10,20,8]"

// Parses the bitmap `data`.
func parse(t *testing.T, data string) graph.Graph {
	t.Helper()
	g, err := graph.ParseFromJson(bytes.NewReader([]byte(data)), graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// The `i`-th test graph: n = 5–20 vertices and n to 2n-1 edges, Hamiltonian for even `i`, random for odd ones.
func testGraph(t *testing.T, r *rand.Rand, i int, kind graph.GraphType) graph.Graph {
	t.Helper()
	n := uint32(5 + i%16)
	edges := min(n+uint32(r.IntN(int(n))), n*(n-1)/2)

	create := creator.HamiltonianWith
	if i%2 == 1 {
		create = creator.RandomWith
	}
	g, err := create(r, n, edges, kind)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// An unseeded generator for testGraph.
func unseeded() *rand.Rand {
	return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
}

// The line through the root: one son's chain reversed, the root, then the other son's chain.
func line(b *bfs.BfsTree, root uint32) []uint32 {
	out := []uint32{}
	for i, son := range b.Sons[root] {
		cur := son
		br, _ := b.ChainFrom(&cur)
		chain := slices.Collect(br)
		if i == 0 {
			slices.Reverse(chain)
			out = append(chain, root)
		} else {
			out = append(out, chain...)
		}
	}
	return out
}

// Every cycle V1 reports must be a real one, checked against the graph, not the tree. `repair` keeps every cycle
// `prune` finds.
func TestV1CyclesAreValid(t *testing.T) {
	r := unseeded()
	found, foundPrune, hamiltonian := 0, 0, 0

	for i := range 3000 {
		g := testGraph(t, r, i, []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP}[i%3])
		n := g.Vertices()

		// A random root: the generated cycle is always 0→1→…→n-1.
		root := uint32(rand.IntN(int(n)))
		b, err := bfs.CreateBfsTree(g, root, 1, true)
		if err != nil {
			continue // a vertex with ≤ 1 edge, or disconnected
		}

		if err := prune(context.Background(), b, root); err != nil {
			t.Fatal(err)
		}
		pruned := isCycle(b, root)
		if err := repair(context.Background(), b, root); err != nil {
			t.Fatal(err)
		}

		if ham, _ := bruteforce.SolverV2(context.Background(), g); ham {
			hamiltonian++
		}
		if pruned {
			foundPrune++
			if !isCycle(b, root) {
				t.Fatalf("graph %d: prune found a cycle and repair lost it", i)
			}
		}
		if !isCycle(b, root) {
			continue
		}
		found++

		l := line(b, root)
		if len(l) != int(n) {
			t.Fatalf("graph %d: line %v doesn't cover %d vertices", i, l, n)
		}
		for j := range l {
			if !g.HasNeighboor(l[j], l[(j+1)%len(l)]) {
				t.Fatalf("graph %d: line %v uses the missing edge %d-%d", i, l, l[j], l[(j+1)%len(l)])
			}
		}
	}

	t.Logf("cycles found on %d (prune alone: %d) of %d Hamiltonian graphs", found, foundPrune, hamiltonian)
}

// A cancelled context stops the pruning before its first pass.
func TestV1Cancelled(t *testing.T) {
	g, err := creator.Random(30, 45, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	for name, v1 := range map[string]func(context.Context, graph.Graph, uint32, bool) (bool, error){"final": FinalV1, "debug": DebugV1} {
		if _, err := v1(ctx, g, 0, true); err != context.Canceled {
			t.Errorf("%s: got %v, want context.Canceled", name, err)
		}
	}
}

// DebugV1 gives FinalV1's answers on the test graphs, from a random root. With BRANCH_PRUNE_STATS on, DebugV1 records
// its run and FinalV1 still records nothing.
func TestV1Versions(t *testing.T) {
	r := unseeded()
	for i := range 1000 {
		g := testGraph(t, r, i, graph.BIT_MAP)
		root := uint32(r.IntN(int(g.Vertices())))
		final, errF := FinalV1(context.Background(), g, root, true)
		debug, errD := DebugV1(context.Background(), g, root, true)
		if final != debug || (errF == nil) != (errD == nil) {
			t.Fatalf("graph %d, root %d: FinalV1 %v (%v), DebugV1 %v (%v)", i, root, final, errF, debug, errD)
		}
	}

	defer func(on bool) { statsEnv = on }(statsEnv)
	statsEnv = true
	g := parse(t, TUG_OF_WAR)

	stats = runStats{}
	if _, err := FinalV1(context.Background(), g, 0, true); err != nil {
		t.Fatal(err)
	}
	if stats.Vertices != 0 || statsOn {
		t.Errorf("FinalV1 recorded stats: %+v", stats)
	}

	if _, err := DebugV1(context.Background(), g, 0, true); err != nil {
		t.Fatal(err)
	}
	if stats.Vertices != g.Vertices() || stats.Phase != "done" || statsOn {
		t.Errorf("DebugV1 recorded vertices %d, phase %q, statsOn %v after; want %d, done, false", stats.Vertices, stats.Phase, statsOn, g.Vertices())
	}
}

// On the line 0 → 1 → 2 → 3 → 4 with chords 0-3 and 1-4, flipping on 0 and 3 reverses 1…3.
func TestFlip(t *testing.T) {
	g := parse(t, PATH_5)
	chords := [][2]uint32{{0, 3}, {1, 4}}

	tests := []struct {
		cross    [][2]uint32
		a, c     uint32
		moved    bool
		want     []uint32
		detached []uint32
	}{
		{chords, 0, 3, true, []uint32{4, 1, 2, 3, 0}, []uint32{}},
		{chords, 0, 2, false, []uint32{4, 3, 2, 1, 0}, []uint32{}},  // 0 isn't adjacent to 2
		{chords, 0, 4, false, []uint32{4, 3, 2, 1, 0}, []uint32{}},  // 4 is the tail: there is no d
		{chords, 1, 3, false, []uint32{4, 3, 2, 1, 0}, []uint32{}},  // 1 isn't adjacent to 3
		{chords[:1], 0, 3, true, []uint32{1, 2, 3, 0}, []uint32{4}}, // 1 isn't adjacent to 4: 4 is left as a piece
	}

	for _, tt := range tests {
		b, err := bfs.CreateBfsTree(g, 0, -1, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range tt.cross {
			b.AddCross(e[0], e[1])
		}

		if moved := flip(b, tt.a, tt.c); moved != tt.moved {
			t.Errorf("flip(%d, %d) = %v, want %v", tt.a, tt.c, moved, tt.moved)
		}
		if got := line(b, 0); !slices.Equal(got, tt.want) {
			t.Errorf("flip(%d, %d): line %v, want %v", tt.a, tt.c, got, tt.want)
		}
		if got := b.Detached(); !slices.Equal(got, tt.detached) {
			t.Errorf("flip(%d, %d): pieces %v, want %v", tt.a, tt.c, got, tt.detached)
		}
	}
}
