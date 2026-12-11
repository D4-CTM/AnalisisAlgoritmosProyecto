package core

import (
	"backend/lib/solvers/hamiltonian/share"
	"backend/lib/solvers/hamiltonian/share/testgraphs"
	"backend/lib/structures/graphs/graph"
	"testing"
)

// checked wraps every stage so the State invariants are verified after each call.
func checked(t *testing.T, stages []NamedStage) []NamedStage {
	t.Helper()
	var out []NamedStage
	for _, stage := range stages {
		out = append(out, NamedStage{stage.Name, func(s *share.State) bool {
			progress := stage.Run(s)
			if err := share.Check(s); err != nil {
				t.Fatalf("after %s: %v", stage.Name, err)
			}
			return progress
		}})
	}

	return out
}

// checkOutcome fails when out claims a cycle that isn't one, a cycle in a graph that has none, or "none" in a graph
// that has one.
func checkOutcome(t *testing.T, g graph.Graph, out share.Outcome, hamiltonian bool, what string) {
	t.Helper()
	switch out.Status {
	case share.Found:
		if err := testgraphs.ValidCycle(g, out.Cycle); err != nil {
			t.Errorf("%s: false cycle %v: %v", what, out.Cycle, err)
		}
		if !hamiltonian {
			t.Errorf("%s: found a cycle in a graph that has none", what)
		}
	case share.ProvenNone:
		if hamiltonian {
			t.Errorf("%s: proved no cycle in a Hamiltonian graph", what)
		}
	}
}
