package core_test

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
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

	if err := core.Build(context.Background(), s, testgraphs.Checked(t, []core.NamedStage{stuck}), 3, false); err != nil {
		t.Fatal(err)
	}
	if calls != 4 || s.Status != core.NotFound {
		t.Errorf("%d tries, status %v; want 4 tries and not found", calls, s.Status)
	}
}

// The wheel: rim 1..12 is a cycle, and the hub 0 is joined to every rim vertex.
func wheel() [][2]uint32 {
	var edges [][2]uint32
	for v := uint32(1); v <= 12; v++ {
		edges = append(edges, [2]uint32{0, v}, [2]uint32{v, v%12 + 1})
	}
	return edges
}

func TestHubs(t *testing.T) {
	hubs := core.Hubs(testgraphs.FreshState(t, 13, wheel()))
	if hubs == nil || hubs.Count() != 1 || !hubs.Has(0) {
		t.Errorf("hubs of the wheel: got %v, want only 0", hubs)
	}

	if hubs := core.Hubs(testgraphs.FreshState(t, 10, testgraphs.Petersen)); hubs != nil {
		t.Errorf("the Petersen graph has no hubs, got %v", hubs)
	}
}

// Without the hub's edges the build covers the rim from a rim root; the hub's edges are back afterwards.
func TestBuildWithoutHubs(t *testing.T) {
	s := testgraphs.FreshState(t, 13, wheel())
	if s.Root != 0 {
		t.Fatalf("root %d, want the hub 0 to start as the highest-degree vertex", s.Root)
	}
	hubs := core.Hubs(s)

	if err := core.BuildWithoutHubs(context.Background(), s, testgraphs.Checked(t, core.Stages()), hubs); err != nil {
		t.Fatal(err)
	}
	if s.Root == 0 {
		t.Error("the build started from the hub")
	}
	if len(s.Line) != 12 || s.PieceOf[0] == core.NoIndex {
		t.Errorf("line %v, pieces %v: want the 12 rim vertices on the line and the hub off it", s.Line, s.Pieces)
	}
	if s.Degree(0) != 12 {
		t.Errorf("hub degree %d after the build, want its 12 edges back", s.Degree(0))
	}
	if err := core.Check(s); err != nil {
		t.Error(err)
	}
}

// With the hubs last the wheel still closes: the hub joins the rim once its edges are back.
func TestBuildHubsLast(t *testing.T) {
	s := testgraphs.FreshState(t, 13, wheel())
	if err := core.Build(context.Background(), s, testgraphs.Checked(t, core.Stages()), 0, true); err != nil {
		t.Fatal(err)
	}
	if s.Status != core.Found {
		t.Fatalf("status %v, want found", s.Status)
	}
	if err := testgraphs.ValidCycle(testgraphs.FromEdges(t, graph.BIT_MAP, 13, wheel()), s.Cycle); err != nil {
		t.Error(err)
	}
}
