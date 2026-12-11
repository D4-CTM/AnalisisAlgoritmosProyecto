package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"context"
	"testing"
)

// stateWith builds the State of a graph with the given line and pieces.
func stateWith(t *testing.T, n uint32, edges [][2]uint32, line []uint32, pieces [][]uint32) *pathcover.State {
	t.Helper()
	s, err := pathcover.NewState(testgraphs.FromEdges(t, graph.BIT_MAP, n, edges), 1)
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

func TestWindowTakesPiece(t *testing.T) {
	// 5 touches 1 and 3 only, never two line neighbours, so take can't place it; the window reorders 1..4 around it.
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {1, 5}, {5, 3}, {2, 4}}
	s := stateWith(t, 6, edges, []uint32{0, 1, 2, 3, 4}, [][]uint32{{5}})
	if pathcover.Take(s) || pathcover.Give(s) {
		t.Fatal("a cheaper stage placed 5; the test needs a new graph")
	}

	if !window(s) {
		t.Fatal("window found nothing")
	}
	if len(s.Line) != 6 || len(s.Pieces) != 0 {
		t.Errorf("line %v, pieces %v: want every vertex on the line", s.Line, s.Pieces)
	}
	if err := pathcover.Check(s); err != nil {
		t.Error(err)
	}
}

func TestWindowKeepsInnerEnds(t *testing.T) {
	// 31 attaches at 14, so the window is Line[5..23] plus 31: it has to start at 5, end at 23 and leave the rest be.
	// One such path is 5..14, 31, 16, 15, 17..23.
	var edges [][2]uint32
	for v := uint32(0); v < 30; v++ {
		edges = append(edges, [2]uint32{v, v + 1})
	}
	edges = append(edges, [2]uint32{14, 31}, [2]uint32{31, 16}, [2]uint32{15, 17})
	line := make([]uint32, 31)
	for i := range line {
		line[i] = uint32(i)
	}
	s := stateWith(t, 32, edges, line, [][]uint32{{31}})

	if !window(s) {
		t.Fatal("window found nothing")
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
	if len(s.Line) != 32 {
		t.Fatalf("line %v: want all 32 vertices", s.Line)
	}
	for i := 0; i <= 5; i++ {
		if s.Line[i] != uint32(i) {
			t.Errorf("line %v: Line[%d] moved", s.Line, i)
		}
	}
	for i := 24; i < 32; i++ {
		if s.Line[i] != uint32(i-1) {
			t.Errorf("line %v: vertex %d moved", s.Line, i-1)
		}
	}
}

func TestWindowReach(t *testing.T) {
	// 8 touches only the pieces 7 and 9, so no plain window holds it; reaching through 7 gives 0, 1, 2, 7, 8, 9, 3..6.
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {2, 7}, {7, 8}, {8, 9}, {9, 3}}
	s := stateWith(t, 10, edges, []uint32{0, 1, 2, 3, 4, 5, 6}, [][]uint32{{7}, {8}, {9}})

	if window(s) {
		t.Fatalf("a plain window placed a piece: line %v, pieces %v", s.Line, s.Pieces)
	}
	if !windowReach(s) {
		t.Fatal("windowReach found nothing")
	}
	if len(s.Line) != 10 || len(s.Pieces) != 0 {
		t.Errorf("line %v, pieces %v: want every vertex on the line", s.Line, s.Pieces)
	}
	if err := pathcover.Check(s); err != nil {
		t.Error(err)
	}
}

func TestCloseWindow(t *testing.T) {
	// The line 0..5 can't close, but 0-2-3-4-5-1-0 is a cycle.
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 1}, {0, 2}}
	s := stateWith(t, 6, edges, []uint32{0, 1, 2, 3, 4, 5}, nil)

	if !closeWindow(s) || !s.CloseIfDone() {
		t.Fatalf("line %v: not closed", s.Line)
	}
	if err := testgraphs.ValidCycle(testgraphs.FromEdges(t, graph.BIT_MAP, 6, edges), s.Cycle); err != nil {
		t.Error(err)
	}
}

func TestCloseWindowWithMiddle(t *testing.T) {
	// A cycle of 30 plus a chord, laid out as a line that starts and ends away from the cycle's missing edge.
	var edges [][2]uint32
	for v := uint32(0); v < 30; v++ {
		edges = append(edges, [2]uint32{v, (v + 1) % 30})
	}
	edges = append(edges, [2]uint32{0, 2})
	line := []uint32{1, 0, 2}
	for v := uint32(3); v < 30; v++ {
		line = append(line, v)
	}
	s := stateWith(t, 30, edges, line, nil)

	if !closeWindow(s) || !s.CloseIfDone() {
		t.Fatalf("line %v: not closed", s.Line)
	}
	if err := testgraphs.ValidCycle(testgraphs.FromEdges(t, graph.BIT_MAP, 30, edges), s.Cycle); err != nil {
		t.Error(err)
	}
}

// Every known Hamiltonian graph closes from every root.
func TestEveryRoot(t *testing.T) {
	for _, kg := range testgraphs.Known {
		if !kg.Hamiltonian {
			continue
		}

		g := testgraphs.FromEdges(t, graph.BIT_MAP, kg.N, kg.Edges)
		for root := range int(kg.N) {
			cfg := DefaultConfig()
			cfg.Root = root
			cfg.Reduce, cfg.Build = checked(t, cfg.Reduce), checked(t, cfg.Build)
			out, err := Solve(context.Background(), g, cfg)
			if err != nil {
				t.Fatalf("%s root %d: %v", kg.Name, root, err)
			}
			if out.Status != pathcover.Found {
				t.Errorf("%s root %d: got %v, want found", kg.Name, root, out.Status)
			}
		}
	}
}
