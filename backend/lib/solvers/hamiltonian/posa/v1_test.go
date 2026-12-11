package posa

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	core "backend/lib/solvers/hamiltonian/posa/core"
	"backend/lib/structures/graphs/graph"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"
)

// checkOutcome fails when out claims a cycle that isn't one, a cycle in a graph that has none, or "none" in a graph
// that has one.
func checkOutcome(t *testing.T, g graph.Graph, out pathcover.Outcome, hamiltonian bool, what string) {
	t.Helper()
	switch out.Status {
	case pathcover.Found:
		if err := testgraphs.ValidCycle(g, out.Cycle); err != nil {
			t.Errorf("%s: false cycle %v: %v", what, out.Cycle, err)
		}
		if !hamiltonian {
			t.Errorf("%s: found a cycle in a graph that has none", what)
		}
	case pathcover.ProvenNone:
		if hamiltonian {
			t.Errorf("%s: proved no cycle in a Hamiltonian graph", what)
		}
	}
}

func TestKnownGraphs(t *testing.T) {
	for _, kg := range testgraphs.Known {
		for _, kind := range testgraphs.Kinds {
			g := testgraphs.FromEdges(t, kind, kg.N, kg.Edges)
			what := fmt.Sprintf("%s (kind %d) posa", kg.Name, kind)

			out, err := core.Solve(context.Background(), g, 1)
			if err != nil {
				t.Fatalf("%s: %v", what, err)
			}
			checkOutcome(t, g, out, kg.Hamiltonian, what)
			if kg.MustFind && out.Status != pathcover.Found {
				t.Errorf("%s: got %v, want found", what, out.Status)
			}
		}
	}
}

// Random graphs with n <= 12 at several densities, labels shuffled: brute force is the ground truth, and the baseline
// may not claim a false cycle.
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
					seed := r.Uint64()
					what := fmt.Sprintf("%s n=%d d=%.2f #%d posa", strategy, n, density, i)

					hamiltonian, err := bruteforce.SolverV2(context.Background(), g)
					if err != nil {
						t.Fatalf("%s: brute force: %v", what, err)
					}
					out, err := core.Solve(context.Background(), g, seed)
					if err != nil {
						t.Fatalf("%s: %v", what, err)
					}
					checkOutcome(t, g, out, hamiltonian, what)
				}
			}
		}
	}
}

func TestLowDegreeFails(t *testing.T) {
	// A path 0-1-2: the ends have one edge each.
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 3, [][2]uint32{{0, 1}, {1, 2}})
	if _, err := core.Solve(context.Background(), g, 1); err == nil {
		t.Error("a vertex with one edge should fail")
	}
}

func TestDispatcher(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 4, testgraphs.Complete(4))
	for _, version := range []string{"", "v1"} {
		solve, err := GetSolver(version)
		if err != nil {
			t.Fatal(err)
		}

		var out pathcover.Outcome
		ok, err := solve(context.Background(), g, &out)
		if err != nil || !ok || out.Status != pathcover.Found {
			t.Errorf("version %q: got (%v, %v, %v), want (true, nil, found)", version, ok, err, out.Status)
		}
		if err := testgraphs.ValidCycle(g, out.Cycle); err != nil {
			t.Errorf("version %q: %v", version, err)
		}

		if ok, err := solve(context.Background(), g); err != nil || !ok {
			t.Errorf("version %q without an outcome: got (%v, %v)", version, ok, err)
		}
	}

	if _, err := GetSolver("v9"); err == nil {
		t.Error("an unknown version should fail")
	}
}

func TestCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	solve, _ := GetSolver("v1")
	if _, err := solve(ctx, testgraphs.FromEdges(t, graph.LIST, 6, testgraphs.Complete(6))); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
