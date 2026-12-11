package pathcover

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"
)

// The versions every test runs.
var testVersions = []string{"v1", "v2"}

func TestKnownGraphs(t *testing.T) {
	for _, version := range testVersions {
		solve, _ := GetSolver(version)
		for _, kg := range testgraphs.Known {
			for _, kind := range testgraphs.Kinds {
				g := testgraphs.FromEdges(t, kind, kg.N, kg.Edges)
				what := fmt.Sprintf("%s (kind %d) pathcover %s", kg.Name, kind, version)

				var out pathcover.Outcome
				if _, err := solve(context.Background(), g, &out); err != nil {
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
// claim neither a false cycle nor a false "none".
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
					hamiltonian, err := bruteforce.SolverV2(context.Background(), g)
					if err != nil {
						t.Fatalf("brute force: %v", err)
					}

					for _, version := range testVersions {
						what := fmt.Sprintf("%s n=%d d=%.2f #%d pathcover %s", strategy, n, density, i, version)
						solve, _ := GetSolver(version)
						var out pathcover.Outcome
						if _, err := solve(context.Background(), g, &out); err != nil {
							t.Fatalf("%s: %v", what, err)
						}
						testgraphs.CheckOutcome(t, g, out, hamiltonian, what)
					}
				}
			}
		}
	}
}

func TestLowDegreeFails(t *testing.T) {
	// A path 0-1-2: the ends have one edge each.
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 3, [][2]uint32{{0, 1}, {1, 2}})
	for _, version := range testVersions {
		solve, _ := GetSolver(version)
		if _, err := solve(context.Background(), g); err == nil {
			t.Errorf("version %q: a vertex with one edge should fail", version)
		}
	}
}

func TestDispatcher(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 4, testgraphs.Complete(4))
	for _, version := range append([]string{""}, testVersions...) {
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
	}

	if _, err := GetSolver("v9"); err == nil {
		t.Error("an unknown version should fail")
	}
}

func TestCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	g := testgraphs.FromEdges(t, graph.LIST, 6, testgraphs.Complete(6))
	for _, version := range testVersions {
		solve, _ := GetSolver(version)
		if _, err := solve(ctx, g); !errors.Is(err, context.Canceled) {
			t.Errorf("version %q: got %v, want context.Canceled", version, err)
		}
	}
}
