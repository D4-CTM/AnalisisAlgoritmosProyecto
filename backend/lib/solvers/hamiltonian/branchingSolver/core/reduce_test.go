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

// freshState builds the starting State of the graph with n vertices and the given edges.
func freshState(t *testing.T, n uint32, edges [][2]uint32) *pathcover.State {
	t.Helper()
	s, err := pathcover.NewState(testgraphs.FromEdges(t, graph.BIT_MAP, n, edges), 1)
	if err != nil {
		t.Fatal(err)
	}
	s.SetContext(context.Background())

	return s
}

// reduce runs the reduction stages on s to a fixpoint, checking the invariants after each stage.
func reduce(t *testing.T, s *pathcover.State) {
	t.Helper()
	if err := pathcover.Repeat(context.Background(), s, checked(t, DefaultConfig().Reduce)); err != nil {
		t.Fatal(err)
	}
}

// graphOf returns the graph of s's usable edges.
func graphOf(t *testing.T, s *pathcover.State) graph.Graph {
	t.Helper()
	g, err := graph.NewEmpty(uint32(s.N), graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}
	for v := range uint32(s.N) {
		for u := range s.Adj[v].All() {
			if v < u {
				g.AddEdge(v, u, 1)
			}
		}
	}

	return g
}

func TestPropagateForcesCycle(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 6, testgraphs.Cycle(6))
	s := freshState(t, 6, testgraphs.Cycle(6))
	if !propagate(s) || s.Status != pathcover.Found {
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
	s := freshState(t, 5, edges)
	propagate(s)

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

func TestReductionsProveNone(t *testing.T) {
	tests := []struct {
		name  string
		n     uint32
		edges [][2]uint32
		stage pathcover.Stage
	}{
		{"two triangles, by propagation", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}, {2, 3}}, propagate},
		{"bowtie, by its cut vertex", 5, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {2, 3}, {3, 4}, {4, 2}}, cutVertex},
		{"two separate triangles", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}}, cutVertex},
		{"K2,3, by a 2-cut with 3 sides", 5, [][2]uint32{{0, 2}, {2, 1}, {0, 3}, {3, 1}, {0, 4}, {4, 1}}, twoCut},
	}

	for _, tt := range tests {
		s := freshState(t, tt.n, tt.edges)
		tt.stage(s)
		if s.Status != pathcover.ProvenNone {
			t.Errorf("%s: status %v, want provenNone", tt.name, s.Status)
		}
	}
}

func TestReductionsLeavePetersen(t *testing.T) {
	petersen := testgraphs.Known[5]
	s := freshState(t, petersen.N, petersen.Edges)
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

func TestTwoCutRemovesEdgeBetweenCutVertices(t *testing.T) {
	// {0, 1} cuts {2, 3} from {4, 5}; the edge 0-1 can't be on a cycle.
	edges := [][2]uint32{{0, 2}, {2, 3}, {3, 1}, {0, 3}, {1, 4}, {4, 5}, {5, 0}, {1, 5}, {0, 1}}
	s := freshState(t, 6, edges)
	if !twoCut(s) {
		t.Fatal("twoCut changed nothing")
	}
	if s.HasEdge(0, 1) || s.Status != pathcover.NotFound {
		t.Errorf("edge 0-1 kept: %v, status %v", s.HasEdge(0, 1), s.Status)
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
		got, err := bruteforce.SolverV2(context.Background(), graphOf(t, s))
		if err == nil && got != want {
			t.Errorf("%s: the reduced graph answers %v, the original %v", what, got, want)
		}
		if err != nil && want {
			t.Errorf("%s: the reduced graph lost a vertex's edges, yet the original is Hamiltonian", what)
		}
	}
}
