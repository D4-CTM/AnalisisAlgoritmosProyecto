package testgraphs

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
	"testing"
)

// FreshState builds the starting State of the graph with n vertices and the given edges.
func FreshState(t *testing.T, n uint32, edges [][2]uint32) *pathcover.State {
	t.Helper()
	s, err := pathcover.NewState(FromEdges(t, graph.BIT_MAP, n, edges), 1)
	if err != nil {
		t.Fatal(err)
	}
	s.SetContext(context.Background())

	return s
}

// StateWith builds the State of a graph with the given line and pieces.
func StateWith(t *testing.T, n uint32, edges [][2]uint32, line []uint32, pieces [][]uint32) *pathcover.State {
	t.Helper()
	s, err := pathcover.NewState(FromEdges(t, graph.BIT_MAP, n, edges), 1)
	if err != nil {
		t.Fatal(err)
	}

	s.Line, s.Pieces = line, pieces
	s.Reindex()
	if err := pathcover.Check(s); err != nil {
		t.Fatalf("starting state: %v", err)
	}

	return s
}

// Checked wraps every stage so the State invariants are verified after each call.
func Checked(t *testing.T, stages []pathcover.NamedStage) []pathcover.NamedStage {
	t.Helper()
	var out []pathcover.NamedStage
	for _, stage := range stages {
		out = append(out, pathcover.NamedStage{Name: stage.Name, Run: func(s *pathcover.State) bool {
			progress := stage.Run(s)
			if err := pathcover.Check(s); err != nil {
				t.Fatalf("after %s: %v", stage.Name, err)
			}
			return progress
		}})
	}

	return out
}

// CheckOutcome fails when out claims a cycle that isn't one, a cycle in a graph that has none, or "none" in a graph
// that has one.
func CheckOutcome(t *testing.T, g graph.Graph, out pathcover.Outcome, hamiltonian bool, what string) {
	t.Helper()
	switch out.Status {
	case pathcover.Found:
		if err := ValidCycle(g, out.Cycle); err != nil {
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

// GraphOf returns the graph of s's usable edges.
func GraphOf(t *testing.T, s *pathcover.State) graph.Graph {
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

// Shift adds k to both ends of every edge.
func Shift(edges [][2]uint32, k uint32) [][2]uint32 {
	out := make([][2]uint32, len(edges))
	for i, e := range edges {
		out[i] = [2]uint32{e[0] + k, e[1] + k}
	}

	return out
}

// TwoK4s joins two copies of K4 through the cut {0, 1}: 0 touches 2, 3 and 6, 7; 1 touches 4, 5 and 8, 9.
var TwoK4s = append(append(append(Shift(Complete(4), 2), Shift(Complete(4), 6)...),
	[2]uint32{0, 2}, [2]uint32{0, 3}, [2]uint32{1, 4}, [2]uint32{1, 5}),
	[2]uint32{0, 6}, [2]uint32{0, 7}, [2]uint32{1, 8}, [2]uint32{1, 9})
