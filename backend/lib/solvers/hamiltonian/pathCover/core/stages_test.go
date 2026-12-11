package core_test

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"slices"
	"testing"
)

// A path 0-1-2-3-4-5-6 plus the edges 6-2 and 6-0.
var pathEdges = [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 2}, {6, 0}}

func TestTake(t *testing.T) {
	// Line 0-1-2; the piece 4-3-5 has only 3 adjacent to both 0 and 1: 3 goes between them, 4 and 5 stay apart.
	edges := [][2]uint32{{0, 1}, {1, 2}, {0, 3}, {1, 3}, {3, 4}, {3, 5}}
	s := testgraphs.StateWith(t, 6, edges, []uint32{0, 1, 2}, [][]uint32{{4, 3, 5}})
	if !core.Take(s) {
		t.Fatal("take found nothing")
	}
	if err := core.Check(s); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Line, []uint32{0, 3, 1, 2}) || len(s.Pieces) != 2 {
		t.Errorf("line %v, pieces %v", s.Line, s.Pieces)
	}
}

func TestTakeLongestStretch(t *testing.T) {
	// Line 0-1; the piece 2-3-4 fits whole between them (0~4, 2~1), and 3 alone also fits (0~3, 3~1).
	edges := [][2]uint32{{0, 1}, {2, 3}, {3, 4}, {0, 4}, {2, 1}, {0, 3}, {3, 1}}
	s := testgraphs.StateWith(t, 5, edges, []uint32{0, 1}, [][]uint32{{2, 3, 4}})
	if !core.Take(s) {
		t.Fatal("take found nothing")
	}
	if err := core.Check(s); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Line, []uint32{0, 4, 3, 2, 1}) {
		t.Errorf("line %v, want the whole piece inserted", s.Line)
	}
}

func TestExtendTakesLongerSide(t *testing.T) {
	// The tail 1 touches 2, the first vertex of the piece 2-3-4-5-6: the whole piece is the longer side.
	s := testgraphs.StateWith(t, 7, pathEdges, []uint32{0, 1}, [][]uint32{{2, 3, 4, 5, 6}})
	if !core.Extend(s) {
		t.Fatal("extend found nothing")
	}
	if !slices.Equal(s.Line, []uint32{0, 1, 2, 3, 4, 5, 6}) || len(s.Pieces) != 0 {
		t.Errorf("line %v, pieces %v", s.Line, s.Pieces)
	}
	if err := core.Check(s); err != nil {
		t.Error(err)
	}
}

func TestExtendAtHead(t *testing.T) {
	// The tail 3 has no off-line neighbour; the head 1 touches 0.
	s := testgraphs.StateWith(t, 7, pathEdges, []uint32{1, 2, 3}, [][]uint32{{0}, {4, 5, 6}})
	s.Adj[3].Remove(4)
	s.Adj[4].Remove(3)
	if !core.Extend(s) {
		t.Fatal("extend found nothing")
	}
	if err := core.Check(s); err != nil {
		t.Fatal(err)
	}
	if len(s.Line) != 4 || !slices.Contains(s.Line, 0) {
		t.Errorf("line %v should hold 0 at one end", s.Line)
	}
}

func TestExtendStartsAtRoot(t *testing.T) {
	s := testgraphs.StateWith(t, 7, pathEdges, nil, [][]uint32{{0}, {1}, {2}, {3}, {4}, {5}, {6}})
	s.Root = 4
	if !core.Extend(s) || !slices.Equal(s.Line, []uint32{4}) {
		t.Errorf("line %v, want [4]", s.Line)
	}
}

func TestRotate(t *testing.T) {
	// Line 0..6 whose tail 6 also touches 2, and whose head 0 touches only 1: the one rotation is on the pivot 2,
	// giving 0 1 2 6 5 4 3 with the new tail 3.
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 2}}
	s := testgraphs.StateWith(t, 7, edges, []uint32{0, 1, 2, 3, 4, 5, 6}, nil)
	if !core.Rotate(s) {
		t.Fatal("rotate found nothing")
	}
	if err := core.Check(s); err != nil {
		t.Fatal(err)
	}
	if want := []uint32{0, 1, 2, 6, 5, 4, 3}; !slices.Equal(s.Line, want) {
		t.Errorf("line %v, want %v", s.Line, want)
	}
	if core.Rotate(s) {
		t.Errorf("the only new ends left (6 at the tail) were already ends, yet rotate moved to %v", s.Line)
	}
}

func TestRotateRunsOut(t *testing.T) {
	// On a cycle every rotation's new end was already an end, or has no pivot: a line can't rotate forever.
	s := testgraphs.StateWith(t, 5, testgraphs.Cycle(5), []uint32{0, 1, 2, 3, 4}, nil)
	for range 2 * s.N {
		if !core.Rotate(s) {
			return
		}
		if err := core.Check(s); err != nil {
			t.Fatal(err)
		}
	}
	t.Error("rotate kept making progress")
}

func TestCloseRotations(t *testing.T) {
	// The cycle 0..5 plus the chord 2-5, laid as the line 0 1 2 5 4 3: its ends don't touch, and the tail 3 rotating on
	// 2 gives 0 1 2 3 4 5, which closes.
	edges := append(testgraphs.Cycle(6), [2]uint32{2, 5})
	s := testgraphs.StateWith(t, 6, edges, []uint32{0, 1, 2, 5, 4, 3}, nil)
	if !core.CloseRotations(s) {
		t.Fatal("closeRotations found nothing")
	}
	if err := core.Check(s); err != nil {
		t.Fatal(err)
	}
	if !s.CloseIfDone() {
		t.Errorf("line %v doesn't close", s.Line)
	}
}

func TestCloseRotationsNoCycle(t *testing.T) {
	// A Hamiltonian path of the Petersen graph, which has no cycle: the search runs out and leaves the line valid.
	s := testgraphs.StateWith(t, 10, testgraphs.Petersen, []uint32{0, 1, 2, 3, 4, 9, 7, 5, 8, 6}, nil)
	if core.CloseRotations(s) {
		t.Fatalf("closed %v, but the Petersen graph has no cycle", s.Line)
	}
	if err := core.Check(s); err != nil {
		t.Fatal(err)
	}
}

func TestCloseRotationsNeedsCompleteLine(t *testing.T) {
	// The same graph as TestCloseRotations with 3 left as a piece: the stage leaves an incomplete line alone.
	edges := append(testgraphs.Cycle(6), [2]uint32{2, 5})
	s := testgraphs.StateWith(t, 6, edges, []uint32{0, 1, 2, 5, 4}, [][]uint32{{3}})
	if core.CloseRotations(s) {
		t.Errorf("moved the incomplete line to %v", s.Line)
	}
}

func TestBfsLine(t *testing.T) {
	// Root 0 with sons 1, 2, 3; 1 continues to 4 and 5, 2 to 6, and 3 touches 6: the line is 5-4-1-0-2-6, piece [3].
	edges := [][2]uint32{{0, 1}, {0, 2}, {0, 3}, {1, 4}, {4, 5}, {2, 6}, {3, 6}, {5, 6}}
	s := testgraphs.StateWith(t, 7, edges, nil, [][]uint32{{0}, {1}, {2}, {3}, {4}, {5}, {6}})
	s.Root = 0

	if !core.BfsLine(s) {
		t.Fatal("bfsLine did nothing on an empty line")
	}
	if err := core.Check(s); err != nil {
		t.Fatal(err)
	}
	if want := []uint32{5, 4, 1, 0, 2, 6}; !slices.Equal(s.Line, want) {
		t.Errorf("line %v, want %v", s.Line, want)
	}
	if core.BfsLine(s) {
		t.Error("bfsLine ran again on a line that already exists")
	}
}

func TestDfsLine(t *testing.T) {
	// The graph of TestBfsLine. The DFS from 0 runs 0-1-4-5-6 and then 2 and 3 off 6, so the line is 2-6-5-4-1-0,
	// piece [3]: as long as the BFS line, but a different path.
	edges := [][2]uint32{{0, 1}, {0, 2}, {0, 3}, {1, 4}, {4, 5}, {2, 6}, {3, 6}, {5, 6}}
	s := testgraphs.StateWith(t, 7, edges, nil, [][]uint32{{0}, {1}, {2}, {3}, {4}, {5}, {6}})
	s.Root = 0

	if !core.DfsLine(s) {
		t.Fatal("dfsLine did nothing on an empty line")
	}
	if err := core.Check(s); err != nil {
		t.Fatal(err)
	}
	if want := []uint32{2, 6, 5, 4, 1, 0}; !slices.Equal(s.Line, want) {
		t.Errorf("line %v, want %v", s.Line, want)
	}
	if core.DfsLine(s) {
		t.Error("dfsLine ran again on a line that already exists")
	}
}
