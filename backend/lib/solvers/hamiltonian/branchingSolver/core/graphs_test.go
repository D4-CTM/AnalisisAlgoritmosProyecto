package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"testing"
)

// checked wraps every stage so the State invariants are verified after each call.
func checked(t *testing.T, stages []pathcover.NamedStage) []pathcover.NamedStage {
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
