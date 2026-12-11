package core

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

// reduce runs the reductions on s to a fixpoint and checks the invariants afterwards.
func reduce(t *testing.T, s *pathcover.State) {
	t.Helper()
	if err := Reduce(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
}

func TestPropagateForcesCycle(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 6, testgraphs.Cycle(6))
	s := testgraphs.FreshState(t, 6, testgraphs.Cycle(6))
	if !Propagate(s) || s.Status != pathcover.Found {
		t.Fatalf("status %v, want found", s.Status)
	}
	if err := testgraphs.ValidCycle(g, s.Cycle); err != nil {
		t.Error(err)
	}
}

func TestPropagateDropsShortClosing(t *testing.T) {
	// 1 has degree 2, so 0-1-2 is forced and the edge 0-2 would close a triangle: it goes, and the rest is forced
	// into the cycle 0-1-2-4-3.
	edges := [][2]uint32{{0, 1}, {1, 2}, {0, 2}, {0, 3}, {2, 4}, {3, 4}}
	s := testgraphs.FreshState(t, 5, edges)
	Propagate(s)

	if s.HasEdge(0, 2) {
		t.Error("the short closing edge 0-2 is still there")
	}
	if s.Status != pathcover.Found {
		t.Fatalf("status %v, want found", s.Status)
	}
	if err := testgraphs.ValidCycle(testgraphs.FromEdges(t, graph.BIT_MAP, 5, edges), s.Cycle); err != nil {
		t.Error(err)
	}
}

// Two triangles joined by the edge 2-3: propagation proves there is no cycle.
func TestReductionsProveNone(t *testing.T) {
	s := testgraphs.FreshState(t, 6, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}, {2, 3}})
	Propagate(s)
	if s.Status != pathcover.ProvenNone {
		t.Errorf("status %v, want provenNone", s.Status)
	}
}

func TestReductionsLeavePetersen(t *testing.T) {
	petersen := testgraphs.Known[5]
	s := testgraphs.FreshState(t, petersen.N, petersen.Edges)
	reduce(t, s)
	if s.Status != pathcover.NotFound {
		t.Errorf("status %v: nothing proves Petersen has no cycle", s.Status)
	}
	for v := range uint32(s.N) {
		if s.Degree(v) != 3 {
			t.Errorf("vertex %d lost an edge", v)
		}
	}
}

// The graph left by the reductions has a cycle exactly when the original does, and a proof of "none" is never wrong.
func TestReductionsKeepCycles(t *testing.T) {
	perCase := 30
	if testing.Short() {
		perCase = 3
	}

	r := rand.New(rand.NewPCG(11, 0))
	for n := uint32(4); n <= 12; n++ {
		for _, density := range []float64{0.15, 0.3, 0.5} {
			for _, strategy := range []string{"random", "hamiltonian"} {
				for i := range perCase {
					g := testgraphs.Random(t, r, strategy, n, density)
					checkReduction(t, g, fmt.Sprintf("%s n=%d d=%.2f #%d", strategy, n, density, i))
				}
			}
		}
	}
}

// checkReduction reduces g and compares the answer brute force gives on the reduced graph with the original's.
func checkReduction(t *testing.T, g graph.Graph, what string) {
	t.Helper()
	want, err := bruteforce.SolverV2(context.Background(), g)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}

	s, err := pathcover.NewState(g, 1)
	if err != nil {
		t.Fatal(err)
	}
	s.SetContext(context.Background())
	reduce(t, s)

	switch s.Status {
	case pathcover.ProvenNone:
		if want {
			t.Errorf("%s: proved no cycle in a Hamiltonian graph", what)
		}
	case pathcover.Found:
		if err := testgraphs.ValidCycle(g, s.Cycle); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	default:
		got, err := bruteforce.SolverV2(context.Background(), testgraphs.GraphOf(t, s))
		if err == nil && got != want {
			t.Errorf("%s: the reduced graph answers %v, the original %v", what, got, want)
		}
		if err != nil && want {
			t.Errorf("%s: the reduced graph lost a vertex's edges, yet the original is Hamiltonian", what)
		}
	}
}
