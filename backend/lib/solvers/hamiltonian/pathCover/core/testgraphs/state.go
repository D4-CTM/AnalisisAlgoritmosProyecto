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
