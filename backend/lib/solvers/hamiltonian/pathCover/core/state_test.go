package core_test

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"testing"
)

func TestNewState(t *testing.T) {
	for _, kind := range testgraphs.Kinds {
		g := testgraphs.FromEdges(t, kind, 5, testgraphs.HouseEdges)
		s, err := core.NewState(g, 1)
		if err != nil {
			t.Fatal(err)
		}

		if err := core.Check(s); err != nil {
			t.Errorf("kind %d: fresh state invalid: %v", kind, err)
		}
		if s.Root != 0 {
			t.Errorf("kind %d: root %d, want 0 (highest degree, lowest label)", kind, s.Root)
		}
		if len(s.Line) != 0 || len(s.Pieces) != 5 {
			t.Errorf("kind %d: line %v, %d pieces; want empty line and 5 single pieces", kind, s.Line, len(s.Pieces))
		}
		for u := range uint32(5) {
			for v := range uint32(5) {
				if s.HasEdge(u, v) != g.HasNeighboor(u, v) {
					t.Errorf("kind %d: edge %d-%d is %v in the state", kind, u, v, s.HasEdge(u, v))
				}
			}
		}
	}
}

func TestValidRejects(t *testing.T) {
	tests := []struct {
		name    string
		corrupt func(s *core.State)
	}{
		{"vertex twice", func(s *core.State) { s.Line = []uint32{0, 1}; s.Pieces = [][]uint32{{1, 2}, {3, 4}}; s.Reindex() }},
		{"vertex missing", func(s *core.State) { s.Line = []uint32{0, 1, 2}; s.Pieces = [][]uint32{{3}}; s.Reindex() }},
		{"line not adjacent", func(s *core.State) { s.Line = []uint32{1, 3}; s.Pieces = [][]uint32{{0}, {2}, {4}}; s.Reindex() }},
		{"piece not adjacent", func(s *core.State) { s.Line = []uint32{0, 1, 2}; s.Pieces = [][]uint32{{4, 2}}; s.Reindex() }},
		{"empty piece", func(s *core.State) { s.Pieces = append(s.Pieces, nil) }},
		{"stale pos", func(s *core.State) { s.Line = []uint32{0, 1}; s.Pieces = [][]uint32{{2, 3, 4}} }},
		{"one-sided edge", func(s *core.State) { s.Adj[1].Remove(2) }},
		{"forced not usable", func(s *core.State) { s.Forced[1].Add(3); s.Forced[3].Add(1) }},
	}

	for _, tt := range tests {
		s, err := core.NewState(testgraphs.FromEdges(t, graph.BIT_MAP, 5, testgraphs.HouseEdges), 1)
		if err != nil {
			t.Fatal(err)
		}

		tt.corrupt(s)
		if core.Check(s) == nil {
			t.Errorf("%s: core.Check accepted a broken state", tt.name)
		}
	}
}

func TestValidAcceptsLineAndPieces(t *testing.T) {
	s, err := core.NewState(testgraphs.FromEdges(t, graph.LIST, 5, testgraphs.HouseEdges), 1)
	if err != nil {
		t.Fatal(err)
	}

	s.Line = []uint32{2, 0, 1}
	s.Pieces = [][]uint32{{3, 4}}
	s.Reindex()
	if err := core.Check(s); err != nil {
		t.Error(err)
	}
}

func TestBitset(t *testing.T) {
	b := core.NewBitset(130)
	for _, v := range []uint32{129, 0, 64, 63} {
		b.Add(v)
	}
	b.Remove(64)

	var got []uint32
	for v := range b.All() {
		got = append(got, v)
	}
	want := []uint32{0, 63, 129}
	if len(got) != len(want) || b.Count() != len(want) {
		t.Fatalf("got %v (count %d), want %v", got, b.Count(), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
