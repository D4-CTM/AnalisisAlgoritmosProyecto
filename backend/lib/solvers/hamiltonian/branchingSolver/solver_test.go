package branchingsolver

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestKnownGraphs(t *testing.T) {
	for _, kg := range testgraphs.Known {
		for _, kind := range testgraphs.Kinds {
			g := testgraphs.FromEdges(t, kind, kg.N, kg.Edges)
			for _, hubsLast := range []bool{false, true} {
				what := fmt.Sprintf("%s (kind %d, hubs last %v)", kg.Name, kind, hubsLast)

				cfg := DefaultConfig()
				cfg.Reduce, cfg.Build = testgraphs.Checked(t, cfg.Reduce), testgraphs.Checked(t, cfg.Build)
				cfg.HubsLast = hubsLast
				out, err := Solve(context.Background(), g, cfg)
				if err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				testgraphs.CheckOutcome(t, g, out, kg.Hamiltonian, what)
				if kg.MustFind && out.Status != pathcover.Found {
					t.Errorf("%s: got %v, want found", what, out.Status)
				}
			}
		}
	}
}

// Random graphs with n <= 12 at several densities, labels shuffled: brute force is the ground truth, and the solver may
// claim neither a false cycle nor a false "none". The Pósa baseline runs the same graphs in posa/v1_test.go.
func TestAgainstBruteForce(t *testing.T) {
	perCase := 40
	if testing.Short() {
		perCase = 2
	}

	r := rand.New(rand.NewPCG(7, 0))
	for n := uint32(4); n <= 12; n++ {
		for _, density := range []float64{0.15, 0.3, 0.5, 0.8} {
			for _, strategy := range []string{"random", "hamiltonian"} {
				for i := range perCase {
					g := testgraphs.Random(t, r, strategy, n, density)
					crossCheck(t, g, r.Uint64(), fmt.Sprintf("%s n=%d d=%.2f #%d", strategy, n, density, i))
				}
			}
		}
	}
}

// crossCheck runs the solver from a random root on g and checks it against brute force.
func crossCheck(t *testing.T, g graph.Graph, seed uint64, what string) {
	t.Helper()
	hamiltonian, err := bruteforce.SolverV2(context.Background(), g)
	if err != nil {
		t.Fatalf("%s: brute force: %v", what, err)
	}

	for _, hubsLast := range []bool{false, true} {
		cfg := DefaultConfig()
		cfg.Reduce, cfg.Build = testgraphs.Checked(t, cfg.Reduce), testgraphs.Checked(t, cfg.Build)
		cfg.Seed = seed
		cfg.Root = int(seed % uint64(g.Vertices()))
		cfg.HubsLast = hubsLast
		out, err := Solve(context.Background(), g, cfg)
		if err != nil {
			t.Fatalf("%s (hubs last %v): %v", what, hubsLast, err)
		}
		testgraphs.CheckOutcome(t, g, out, hamiltonian, fmt.Sprintf("%s (hubs last %v)", what, hubsLast))
	}
}

func TestLowDegreeFails(t *testing.T) {
	// A path 0-1-2: the ends have one edge each.
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 3, [][2]uint32{{0, 1}, {1, 2}})
	if _, err := Solve(context.Background(), g, DefaultConfig()); err == nil {
		t.Error("Solve: a vertex with one edge should fail")
	}
}

func TestBadRoot(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Root = 4
	if _, err := Solve(context.Background(), testgraphs.FromEdges(t, graph.BIT_MAP, 4, testgraphs.Complete(4)), cfg); err == nil {
		t.Error("a root out of range should fail")
	}
}

// Every known Hamiltonian graph closes from every root.
func TestEveryRoot(t *testing.T) {
	for _, kg := range testgraphs.Known {
		if !kg.Hamiltonian {
			continue
		}

		g := testgraphs.FromEdges(t, graph.BIT_MAP, kg.N, kg.Edges)
		for root := range int(kg.N) {
			cfg := DefaultConfig()
			cfg.Root = root
			cfg.Reduce, cfg.Build = testgraphs.Checked(t, cfg.Reduce), testgraphs.Checked(t, cfg.Build)
			out, err := Solve(context.Background(), g, cfg)
			if err != nil {
				t.Fatalf("%s root %d: %v", kg.Name, root, err)
			}
			if out.Status != pathcover.Found {
				t.Errorf("%s root %d: got %v, want found", kg.Name, root, out.Status)
			}
		}
	}
}

// The compact version is v1 written as plain calls: on every known graph and every random cross-check graph it gives
// the same status and the same cycle.
func TestCompactMatchesV1(t *testing.T) {
	var graphs []graph.Graph
	for _, kg := range testgraphs.Known {
		graphs = append(graphs, testgraphs.FromEdges(t, graph.BIT_MAP, kg.N, kg.Edges))
	}
	r := rand.New(rand.NewPCG(11, 0))
	for n := uint32(4); n <= 14; n++ {
		for _, density := range []float64{0.15, 0.3, 0.5} {
			for _, strategy := range []string{"random", "hamiltonian"} {
				graphs = append(graphs, testgraphs.Random(t, r, strategy, n, density))
			}
		}
	}

	for i, g := range graphs {
		want, errV1 := SolverV1(context.Background(), g)
		got, errCompact := SolverCompact(context.Background(), g)
		if (errV1 == nil) != (errCompact == nil) {
			t.Fatalf("graph %d: v1 error %v, compact error %v", i, errV1, errCompact)
		}
		if got.Status != want.Status || !slices.Equal(got.Cycle, want.Cycle) {
			t.Errorf("graph %d: compact (%v, %v), v1 (%v, %v)", i, got.Status, got.Cycle, want.Status, want.Cycle)
		}
	}
}
