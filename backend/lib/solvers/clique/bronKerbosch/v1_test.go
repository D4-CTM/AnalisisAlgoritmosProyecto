package bronkerbosch

import (
	"backend/lib/solvers"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"math/rand/v2"
	"testing"
)

// Builds an unweighted BitMapGraph from an edge list.
func bitMapFromEdges(verts uint32, edges [][2]uint32) *graph.BitMapGraph {
	g, err := graph.NewEmpty(verts, graph.BIT_MAP)
	if err != nil {
		panic(err)
	}
	for _, e := range edges {
		g.AddEdge(e[0], e[1], 1)
	}
	return g.(*graph.BitMapGraph)
}

// Builds a complete graph K_n in the requested representation.
func completeGraph(n uint32, kind graph.GraphType) graph.Graph {
	g, err := graph.NewEmpty(n, kind)
	if err != nil {
		panic(err)
	}
	for i := range n {
		for j := i + 1; j < n; j++ {
			g.AddEdge(i, j, 1)
		}
	}
	return g
}

// Independently verifies that `verts` forms a valid k-clique in `g`.
func verifyClique(t *testing.T, g graph.Graph, verts []uint32, k uint32) {
	t.Helper()
	if uint32(len(verts)) != k {
		t.Fatalf("clique length = %d, want %d (verts=%v)", len(verts), k, verts)
	}
	seen := make(map[uint32]bool, k)
	for i, u := range verts {
		if u >= g.Vertices() {
			t.Fatalf("vertex %d out of range [0, %d)", u, g.Vertices())
		}
		if seen[u] {
			t.Fatalf("duplicate vertex %d in clique %v", u, verts)
		}
		seen[u] = true
		for j := i + 1; j < len(verts); j++ {
			if !g.HasNeighboor(u, verts[j]) {
				t.Fatalf("missing edge (%d, %d) in reported clique %v", u, verts[j], verts)
			}
		}
	}
}

// Pure brute-force reference checker over all C(n, k) subsets, used only as test ground truth.
func naiveHasClique(g graph.Graph, k uint32) bool {
	n := g.Vertices()
	if k == 0 || k > n {
		return false
	}
	picked := make([]uint32, 0, k)
	var rec func(start uint32) bool
	rec = func(start uint32) bool {
		if uint32(len(picked)) == k {
			return true
		}
		need := k - uint32(len(picked))
		for v := start; v+need <= n; v++ {
			ok := true
			for _, u := range picked {
				if !g.HasNeighboor(u, v) {
					ok = false
					break
				}
			}
			if ok {
				picked = append(picked, v)
				if rec(v + 1) {
					return true
				}
				picked = picked[:len(picked)-1]
			}
		}
		return false
	}
	return rec(0)
}

type solverEntry struct {
	name  string
	solve func(context.Context, graph.Graph, uint32, *[]uint32) (bool, error)
}

var allSolvers = []solverEntry{
	{"v1", SolverV1},
	{"v2", SolverV2},
}

func TestSolverCompleteGraphsAllKinds(t *testing.T) {
	for _, sv := range allSolvers {
		t.Run(sv.name, func(t *testing.T) {
			for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
				g := completeGraph(6, kind)

				for k := uint32(1); k <= 6; k++ {
					var found []uint32
					ok, err := sv.solve(context.Background(), g, k, &found)
					if err != nil || !ok {
						t.Fatalf("kind=%d k=%d: got (%v, %v), want (true, nil)", kind, k, ok, err)
					}
					verifyClique(t, g, found, k)
				}

				if ok, err := sv.solve(context.Background(), g, 7, nil); err != nil || ok {
					t.Fatalf("kind=%d k=7: got (%v, %v), want (false, nil)", kind, ok, err)
				}
			}
		})
	}
}

func TestSolverKnownGraphs(t *testing.T) {
	// Petersen graph is triangle-free (max clique size = 2).
	petersen := bitMapFromEdges(10, [][2]uint32{
		{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0},
		{5, 7}, {7, 9}, {9, 6}, {6, 8}, {8, 5},
		{0, 5}, {1, 6}, {2, 7}, {3, 8}, {4, 9},
	})

	// Complete bipartite K_{3,3} is triangle-free (max clique size = 2).
	k33 := bitMapFromEdges(6, [][2]uint32{
		{0, 3}, {0, 4}, {0, 5},
		{1, 3}, {1, 4}, {1, 5},
		{2, 3}, {2, 4}, {2, 5},
	})

	// Disconnected graph: isolated vertices + a single K_4 on {4, 5, 6, 7}.
	disconnected := bitMapFromEdges(9, [][2]uint32{
		{0, 1},
		{4, 5}, {4, 6}, {4, 7}, {5, 6}, {5, 7}, {6, 7},
	})

	// Valorant-inspired synergy graph (8 agents): {0,1,2,3,4} form a 5-agent clique, others have partial synergy.
	valorantMini := bitMapFromEdges(8, [][2]uint32{
		{0, 1}, {0, 2}, {0, 3}, {0, 4},
		{1, 2}, {1, 3}, {1, 4},
		{2, 3}, {2, 4},
		{3, 4},
		{0, 5}, {1, 5}, {2, 5},
		{5, 6}, {6, 7}, {3, 7},
	})

	cases := []struct {
		name string
		g    graph.Graph
		k    uint32
		want bool
	}{
		{"petersen k=2", petersen, 2, true},
		{"petersen k=3", petersen, 3, false},
		{"k33 k=2", k33, 2, true},
		{"k33 k=3", k33, 3, false},
		{"disconnected k=4", disconnected, 4, true},
		{"disconnected k=5", disconnected, 5, false},
		{"valorant k=5", valorantMini, 5, true},
		{"valorant k=6", valorantMini, 6, false},
	}

	for _, sv := range allSolvers {
		for _, tc := range cases {
			t.Run(sv.name+"/"+tc.name, func(t *testing.T) {
				var found []uint32
				ok, err := sv.solve(context.Background(), tc.g, tc.k, &found)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if ok != tc.want {
					t.Fatalf("got %v, want %v", ok, tc.want)
				}
				if ok {
					verifyClique(t, tc.g, found, tc.k)
				}
			})
		}
	}
}

// Exercises multi-word bitmaps (n > 64) with a planted 5-clique spanning two uint64 words.
func TestSolverMultiWordBitMap(t *testing.T) {
	planted := []uint32{5, 33, 64, 71, 79}
	var edges [][2]uint32
	for i := range planted {
		for j := i + 1; j < len(planted); j++ {
			edges = append(edges, [2]uint32{planted[i], planted[j]})
		}
	}
	// Add noise edges outside the planted clique.
	for v := uint32(0); v < 79; v++ {
		edges = append(edges, [2]uint32{v, v + 1})
	}

	g := bitMapFromEdges(80, edges)

	for _, sv := range allSolvers {
		t.Run(sv.name, func(t *testing.T) {
			var found []uint32
			ok, err := sv.solve(context.Background(), g, 5, &found)
			if err != nil || !ok {
				t.Fatalf("k=5 on 80-vertex graph: got (%v, %v), want (true, nil)", ok, err)
			}
			verifyClique(t, g, found, 5)

			if ok, err := sv.solve(context.Background(), g, 6, nil); err != nil || ok {
				t.Fatalf("k=6 on 80-vertex graph: got (%v, %v), want (false, nil)", ok, err)
			}
		})
	}
}

func TestSolverMatchesNaiveOnRandomGraphs(t *testing.T) {
	configs := [][3]uint32{
		// {verts, edges, k}
		{10, 20, 3},
		{10, 30, 4},
		{12, 42, 4},
		{12, 50, 5},
		{14, 55, 5},
	}

	for _, cfg := range configs {
		verts, edges, k := cfg[0], cfg[1], cfg[2]
		for seed := uint64(1); seed <= 30; seed++ {
			rng := rand.New(rand.NewPCG(seed, seed))
			g, err := creator.RandomWith(rng, verts, edges, graph.BIT_MAP)
			if err != nil {
				t.Fatal(err)
			}

			want := naiveHasClique(g, k)
			for _, sv := range allSolvers {
				var found []uint32
				ok, err := sv.solve(context.Background(), g, k, &found)
				if err != nil {
					t.Fatalf("%s seed=%d verts=%d edges=%d k=%d: unexpected err %v", sv.name, seed, verts, edges, k, err)
				}
				if ok != want {
					t.Fatalf("%s seed=%d verts=%d edges=%d k=%d: got=%v naive=%v", sv.name, seed, verts, edges, k, ok, want)
				}
				if ok {
					verifyClique(t, g, found, k)
				}
			}
		}
	}
}

func TestSolverErrors(t *testing.T) {
	valid := bitMapFromEdges(3, [][2]uint32{{0, 1}, {1, 2}})
	empty := &graph.BitMapGraph{VertCount: 0}

	for _, sv := range allSolvers {
		t.Run(sv.name, func(t *testing.T) {
			if _, err := sv.solve(context.Background(), nil, 2, nil); err == nil {
				t.Errorf("nil graph: expected an error")
			}
			if _, err := sv.solve(context.Background(), valid, 0, nil); err == nil {
				t.Errorf("k=0: expected an error")
			}
			if _, err := sv.solve(context.Background(), empty, 1, nil); err == nil {
				t.Errorf("0 vertices: expected an error")
			}
		})
	}
}

func TestGetSolverAndDispatcher(t *testing.T) {
	for _, version := range []string{"", "v1", "v2"} {
		solve, err := GetSolver(version)
		if err != nil {
			t.Fatalf("%q: %v", version, err)
		}

		g := completeGraph(4, graph.BIT_MAP)
		var picked []uint32
		ok, _, err := solvers.ExecuteSolver(context.Background(), solve, g, uint32(4), &picked)
		if err != nil || !ok {
			t.Fatalf("%q execute with out: got (%v, %v), want (true, nil)", version, ok, err)
		}
		verifyClique(t, g, picked, 4)

		// Optional output omitted.
		ok, _, err = solvers.ExecuteSolver(context.Background(), solve, g, uint32(4))
		if err != nil || !ok {
			t.Fatalf("%q execute without out: got (%v, %v), want (true, nil)", version, ok, err)
		}
	}

	for _, version := range []string{"v3", "V1", "1"} {
		if _, err := GetSolver(version); err == nil {
			t.Errorf("%q: expected an error", version)
		}
	}

	solve, _ := GetSolver("v1")
	g := completeGraph(3, graph.BIT_MAP)
	if _, _, err := solvers.ExecuteSolver(context.Background(), solve, g); err == nil {
		t.Errorf("missing k argument: expected an error")
	}
	if _, _, err := solvers.ExecuteSolver(context.Background(), solve, g, "not-a-uint32"); err == nil {
		t.Errorf("wrong k type: expected an error")
	}
	if _, _, err := solvers.ExecuteSolver(context.Background(), solve, g, uint32(3), "not-a-pointer"); err == nil {
		t.Errorf("wrong out type: expected an error")
	}
}

func TestSolverV2MatchesV1OnMediumGraphs(t *testing.T) {
	for seed := uint64(1); seed <= 40; seed++ {
		rng := rand.New(rand.NewPCG(seed, seed+100))
		g, err := creator.RandomWith(rng, 28, 120, graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}

		for _, k := range []uint32{4, 5, 6} {
			want, err := SolverV1(context.Background(), g, k, nil)
			if err != nil {
				t.Fatalf("v1 seed=%d k=%d: %v", seed, k, err)
			}

			var found []uint32
			got, err := SolverV2(context.Background(), g, k, &found)
			if err != nil {
				t.Fatalf("v2 seed=%d k=%d: %v", seed, k, err)
			}
			if got != want {
				t.Fatalf("seed=%d k=%d: v2=%v v1=%v", seed, k, got, want)
			}
			if got {
				verifyClique(t, g, found, k)
			}
		}
	}
}

func TestSolverCancelled(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 42))
	g, err := creator.RandomWith(rng, 30, 200, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	for _, sv := range allSolvers {
		t.Run(sv.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			if _, err := sv.solve(ctx, g, 5, nil); err != context.Canceled {
				t.Errorf("got %v, want context.Canceled", err)
			}
		})
	}
}
