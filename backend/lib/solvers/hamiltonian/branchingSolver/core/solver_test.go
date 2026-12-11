package core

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
			what := fmt.Sprintf("%s (kind %d)", kg.Name, kind)

			cfg := DefaultConfig()
			cfg.Reduce, cfg.Build = checked(t, cfg.Reduce), checked(t, cfg.Build)
			out, err := Solve(context.Background(), g, cfg)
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

	cfg := DefaultConfig()
	cfg.Reduce, cfg.Build = checked(t, cfg.Reduce), checked(t, cfg.Build)
	cfg.Seed = seed
	cfg.Root = int(seed % uint64(g.Vertices()))
	out, err := Solve(context.Background(), g, cfg)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	checkOutcome(t, g, out, hamiltonian, what)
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

// A build that never makes progress runs once, then once more per restart, each time on a fresh line from a new root.
func TestRestarts(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 10, testgraphs.Petersen)
	calls := 0
	stuck := pathcover.NamedStage{Name: "stuck", Run: func(s *pathcover.State) bool {
		calls++
		if len(s.Line) != 0 || len(s.Pieces) != s.N {
			t.Errorf("try %d: line %v, %d pieces; want a fresh start", calls, s.Line, len(s.Pieces))
		}
		return false
	}}

	cfg := Config{Build: checked(t, []pathcover.NamedStage{stuck}), Root: -1, Restarts: 3}
	out, err := Solve(context.Background(), g, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 4 || out.Status != pathcover.NotFound {
		t.Errorf("%d tries, status %v; want 4 tries and not found", calls, out.Status)
	}
}

// Restarts never build from the same root twice, so with more restarts than vertices the build runs once per vertex.
func TestRestartsTryEveryRootOnce(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 10, testgraphs.Petersen)
	var roots []uint32
	stuck := pathcover.NamedStage{Name: "stuck", Run: func(s *pathcover.State) bool {
		roots = append(roots, s.Root)
		return false
	}}

	cfg := Config{Build: checked(t, []pathcover.NamedStage{stuck}), Root: -1, Restarts: 100}
	if _, err := Solve(context.Background(), g, cfg); err != nil {
		t.Fatal(err)
	}
	if sorted := slices.Sorted(slices.Values(roots)); !slices.Equal(sorted, []uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}) {
		t.Errorf("roots tried %v: want each of the 10 vertices once", roots)
	}
}
