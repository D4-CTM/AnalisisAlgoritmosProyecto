package core_test

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"testing"
)

// A restart starts over on a fresh line, every vertex its own piece, from a root in range; what the stages learned
// about the edges carries over.
func TestRestarts(t *testing.T) {
	s := testgraphs.FreshState(t, 10, testgraphs.Petersen)
	for try := 1; try <= 3; try++ {
		if !core.BfsLine(s) {
			t.Fatalf("try %d: bfsLine made no line", try)
		}
		s.RemoveEdge(0, 1)
		s.Restart()

		if len(s.Line) != 0 || len(s.Pieces) != s.N {
			t.Errorf("try %d: line %v, %d pieces; want a fresh start", try, s.Line, len(s.Pieces))
		}
		if int(s.Root) >= s.N {
			t.Errorf("try %d: root %d out of range", try, s.Root)
		}
		if s.HasEdge(0, 1) {
			t.Errorf("try %d: a removed edge came back", try)
		}
		if s.Stats.Moves["restart"] != try {
			t.Errorf("try %d: %d restarts counted", try, s.Stats.Moves["restart"])
		}
		if err := core.Check(s); err != nil {
			t.Fatalf("try %d: %v", try, err)
		}
	}
}
