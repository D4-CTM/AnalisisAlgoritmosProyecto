package core_test

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"context"
	"testing"
)

// A build that never makes progress runs once, then once more per restart, each time on a fresh line from a new root.
func TestRestarts(t *testing.T) {
	s := testgraphs.FreshState(t, 10, testgraphs.Petersen)
	calls := 0
	stuck := core.NamedStage{Name: "stuck", Run: func(s *core.State) bool {
		calls++
		if len(s.Line) != 0 || len(s.Pieces) != s.N {
			t.Errorf("try %d: line %v, %d pieces; want a fresh start", calls, s.Line, len(s.Pieces))
		}
		return false
	}}

	if err := core.Build(context.Background(), s, testgraphs.Checked(t, []core.NamedStage{stuck}), 3); err != nil {
		t.Fatal(err)
	}
	if calls != 4 || s.Status != core.NotFound {
		t.Errorf("%d tries, status %v; want 4 tries and not found", calls, s.Status)
	}
}
