package branchingsolver

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestKnownGraphs(t *testing.T) {
	for _, kg := range testgraphs.Known {
		for _, kind := range testgraphs.Kinds {
			g := testgraphs.FromEdges(t, kind, kg.N, kg.Edges)
			what := fmt.Sprintf("%s (kind %d)", kg.Name, kind)

			out, err := solveFrom(t, g, 0, -1, pathcover.BfsLine)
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

// crossCheck runs the solver from a random root on g, with each starting line, and checks it against brute force.
func crossCheck(t *testing.T, g graph.Graph, seed uint64, what string) {
	t.Helper()
	hamiltonian, err := bruteforce.SolverV2(context.Background(), g)
	if err != nil {
		t.Fatalf("%s: brute force: %v", what, err)
	}

	starts := map[string]func(*pathcover.State) bool{
		"bfs":    pathcover.BfsLine,
		"dfs":    pathcover.DfsLine,
		"notree": func(*pathcover.State) bool { return false },
	}
	for name, start := range starts {
		out, err := solveFrom(t, g, seed, int(seed%uint64(g.Vertices())), start)
		if err != nil {
			t.Fatalf("%s (%s): %v", what, name, err)
		}
		testgraphs.CheckOutcome(t, g, out, hamiltonian, fmt.Sprintf("%s (%s)", what, name))
	}
}

// solveFrom runs the solver on g with `seed`, from `root` (the highest-degree vertex when negative), laying each try's
// first line with `start`, and checks the State invariants once it is done.
func solveFrom(t *testing.T, g graph.Graph, seed uint64, root int, start func(*pathcover.State) bool) (pathcover.Outcome, error) {
	t.Helper()
	s, err := pathcover.NewState(g, seed)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}
	if root >= 0 {
		s.Root = uint32(root)
	}

	if err := solve(context.Background(), s, start, RESTARTS); err != nil {
		return pathcover.Outcome{}, err
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
	return s.Outcome(), nil
}

func TestLowDegreeFails(t *testing.T) {
	// A path 0-1-2: the ends have one edge each.
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 3, [][2]uint32{{0, 1}, {1, 2}})
	if _, err := SolverV1(context.Background(), g, RESTARTS); err == nil {
		t.Error("SolverV1: a vertex with one edge should fail")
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
			out, err := solveFrom(t, g, 0, root, pathcover.BfsLine)
			if err != nil {
				t.Fatalf("%s root %d: %v", kg.Name, root, err)
			}
			if out.Status != pathcover.Found {
				t.Errorf("%s root %d: got %v, want found", kg.Name, root, out.Status)
			}
		}
	}
}
