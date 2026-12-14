package windowheldkarp

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestKnownGraphs(t *testing.T) {
	for _, kg := range testgraphs.Known {
		for _, kind := range testgraphs.Kinds {
			g := testgraphs.FromEdges(t, kind, kg.N, kg.Edges)
			if ok, err := SolverV1(context.Background(), g); err != nil || ok != kg.Hamiltonian {
				t.Errorf("%s (kind %d): got (%v, %v), want (%v, nil)", kg.Name, kind, ok, err, kg.Hamiltonian)
			}
		}
	}
}

// Random graphs with n <= 12 at several densities, labels shuffled: brute force is the ground truth.
func TestAgainstBruteForce(t *testing.T) {
	perCase := 40
	if testing.Short() {
		perCase = 2
	}

	r := rand.New(rand.NewPCG(13, 0))
	for n := uint32(4); n <= 12; n++ {
		for _, density := range []float64{0.15, 0.3, 0.5, 0.8} {
			for _, strategy := range []string{"random", "hamiltonian"} {
				for i := range perCase {
					g := testgraphs.Random(t, r, strategy, n, density)
					what := fmt.Sprintf("%s n=%d d=%.2f #%d", strategy, n, density, i)

					want, wantErr := bruteforce.SolverV2(context.Background(), g)
					ok, err := SolverV1(context.Background(), g)
					if (wantErr != nil) != (err != nil) || ok != want {
						t.Fatalf("%s: got (%v, %v), brute force (%v, %v)", what, ok, err, want, wantErr)
					}
				}
			}
		}
	}
}

func TestSizes(t *testing.T) {
	complete := testgraphs.FromEdges(t, graph.BIT_MAP, MAX_VERTICES, testgraphs.Complete(MAX_VERTICES))
	if ok, err := SolverV1(context.Background(), complete); err != nil || !ok {
		t.Errorf("K%d: got (%v, %v), want (true, nil)", MAX_VERTICES, ok, err)
	}

	for name, g := range map[string]graph.Graph{
		"single":       testgraphs.FromEdges(t, graph.BIT_MAP, 1, nil),
		"two vertices": testgraphs.FromEdges(t, graph.BIT_MAP, 2, [][2]uint32{{0, 1}}),
		"too large":    testgraphs.FromEdges(t, graph.BIT_MAP, MAX_VERTICES+1, testgraphs.Cycle(MAX_VERTICES+1)),
		"low degree":   testgraphs.FromEdges(t, graph.BIT_MAP, 3, [][2]uint32{{0, 1}, {1, 2}}),
	} {
		if _, err := SolverV1(context.Background(), g); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestDispatcher(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 4, testgraphs.Complete(4))
	for _, version := range []string{"", "v1"} {
		solve, err := GetSolver(version)
		if err != nil {
			t.Fatal(err)
		}
		if ok, err := solve(context.Background(), g); err != nil || !ok {
			t.Errorf("version %q: got (%v, %v), want (true, nil)", version, ok, err)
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
	if _, err := SolverV1(ctx, g); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
