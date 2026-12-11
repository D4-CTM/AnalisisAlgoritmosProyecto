package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"slices"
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

// A path 0-1-2-3-4-5-6 plus the edges 6-2 and 6-0.
var pathEdges = [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 2}, {6, 0}}

func TestCutStretch(t *testing.T) {
	s := stateWith(t, 7, pathEdges, []uint32{0}, [][]uint32{{1, 2, 3}, {4, 5, 6}})

	taken := s.CutStretch(0, 1, 2)
	if !slices.Equal(taken, []uint32{2, 3}) || !slices.Equal(s.Pieces[0], []uint32{1}) {
		t.Errorf("to the last vertex: took %v, left %v", taken, s.Pieces)
	}

	taken = s.CutStretch(1, 1, 0)
	if !slices.Equal(taken, []uint32{5, 4}) || !slices.Equal(s.Pieces[1], []uint32{6}) {
		t.Errorf("backwards to the first vertex: took %v, left %v", taken, s.Pieces)
	}

	taken = s.CutStretch(0, 0, 0)
	if !slices.Equal(taken, []uint32{1}) || len(s.Pieces) != 1 || s.PieceOf[6] != 0 {
		t.Errorf("emptied piece: took %v, left %v, pieceOf[6] %d", taken, s.Pieces, s.PieceOf[6])
	}
}

func TestCutStretchSplitsPiece(t *testing.T) {
	s := stateWith(t, 7, pathEdges, []uint32{0}, [][]uint32{{1, 2, 3, 4, 5, 6}})

	taken := s.CutStretch(0, 3, 2)
	if !slices.Equal(taken, []uint32{4, 3}) {
		t.Errorf("took %v, want [4 3]", taken)
	}
	if len(s.Pieces) != 2 || !slices.Equal(s.Pieces[0], []uint32{1, 2}) || !slices.Equal(s.Pieces[1], []uint32{5, 6}) {
		t.Errorf("left %v, want [[1 2] [5 6]]", s.Pieces)
	}
	if s.PieceOf[5] != 1 || s.PieceOf[2] != 0 || s.PieceOf[4] != pathcover.NoIndex {
		t.Errorf("pieceOf %v", s.PieceOf)
	}
	if s.Pos[5] != 0 || s.Pos[6] != 1 || s.Pos[2] != 1 {
		t.Errorf("pos %v: the right side should be renumbered from 0, the left side kept", s.Pos)
	}
}

func TestTake(t *testing.T) {
	// Line 0-1-2; the piece 4-3-5 has only 3 adjacent to both 0 and 1: 3 goes between them, 4 and 5 stay apart.
	edges := [][2]uint32{{0, 1}, {1, 2}, {0, 3}, {1, 3}, {3, 4}, {3, 5}}
	s := stateWith(t, 6, edges, []uint32{0, 1, 2}, [][]uint32{{4, 3, 5}})
	if !take(s) {
		t.Fatal("take found nothing")
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Line, []uint32{0, 3, 1, 2}) || len(s.Pieces) != 2 {
		t.Errorf("line %v, pieces %v", s.Line, s.Pieces)
	}
}

func TestTakeLongestStretch(t *testing.T) {
	// Line 0-1; the piece 2-3-4 fits whole between them (0~4, 2~1), and 3 alone also fits (0~3, 3~1).
	edges := [][2]uint32{{0, 1}, {2, 3}, {3, 4}, {0, 4}, {2, 1}, {0, 3}, {3, 1}}
	s := stateWith(t, 5, edges, []uint32{0, 1}, [][]uint32{{2, 3, 4}})
	if !take(s) {
		t.Fatal("take found nothing")
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Line, []uint32{0, 4, 3, 2, 1}) {
		t.Errorf("line %v, want the whole piece inserted", s.Line)
	}
}

func TestGive(t *testing.T) {
	// Pieces 3-4 and 5-6 touch through 4~6: they become 3-4-6-5. The single 2 touches nothing off the line.
	edges := [][2]uint32{{0, 1}, {0, 2}, {1, 2}, {3, 4}, {5, 6}, {4, 6}}
	s := stateWith(t, 7, edges, []uint32{0, 1}, [][]uint32{{2}, {3, 4}, {5, 6}})
	if !give(s) {
		t.Fatal("give found nothing")
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
	if len(s.Pieces) != 2 || !slices.Equal(s.Pieces[s.PieceOf[3]], []uint32{3, 4, 6, 5}) {
		t.Errorf("pieces %v", s.Pieces)
	}
	if give(s) {
		t.Errorf("no ends touch any more, yet give joined %v", s.Pieces)
	}
}

func TestExtendTakesLongerSide(t *testing.T) {
	// The tail 1 touches 2, the first vertex of the piece 2-3-4-5-6: the whole piece is the longer side.
	s := stateWith(t, 7, pathEdges, []uint32{0, 1}, [][]uint32{{2, 3, 4, 5, 6}})
	if !extend(s) {
		t.Fatal("extend found nothing")
	}
	if !slices.Equal(s.Line, []uint32{0, 1, 2, 3, 4, 5, 6}) || len(s.Pieces) != 0 {
		t.Errorf("line %v, pieces %v", s.Line, s.Pieces)
	}
	if err := pathcover.Check(s); err != nil {
		t.Error(err)
	}
}

func TestExtendAtHead(t *testing.T) {
	// The tail 3 has no off-line neighbour; the head 1 touches 0.
	s := stateWith(t, 7, pathEdges, []uint32{1, 2, 3}, [][]uint32{{0}, {4, 5, 6}})
	s.Adj[3].Remove(4)
	s.Adj[4].Remove(3)
	if !extend(s) {
		t.Fatal("extend found nothing")
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
	if len(s.Line) != 4 || !slices.Contains(s.Line, 0) {
		t.Errorf("line %v should hold 0 at one end", s.Line)
	}
}

func TestExtendStartsAtRoot(t *testing.T) {
	s := stateWith(t, 7, pathEdges, nil, [][]uint32{{0}, {1}, {2}, {3}, {4}, {5}, {6}})
	s.Root = 4
	if !extend(s) || !slices.Equal(s.Line, []uint32{4}) {
		t.Errorf("line %v, want [4]", s.Line)
	}
}

func TestRotate(t *testing.T) {
	// Line 0..6 whose tail 6 also touches 2, and whose head 0 touches only 1: the one rotation is on the pivot 2,
	// giving 0 1 2 6 5 4 3 with the new tail 3.
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 2}}
	s := stateWith(t, 7, edges, []uint32{0, 1, 2, 3, 4, 5, 6}, nil)
	if !rotate(s) {
		t.Fatal("rotate found nothing")
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
	if want := []uint32{0, 1, 2, 6, 5, 4, 3}; !slices.Equal(s.Line, want) {
		t.Errorf("line %v, want %v", s.Line, want)
	}
	if rotate(s) {
		t.Errorf("the only new ends left (6 at the tail) were already ends, yet rotate moved to %v", s.Line)
	}
}

func TestRotateRunsOut(t *testing.T) {
	// On a cycle every rotation's new end was already an end, or has no pivot: a line can't rotate forever.
	s := stateWith(t, 5, testgraphs.Cycle(5), []uint32{0, 1, 2, 3, 4}, nil)
	for range 2 * s.N {
		if !rotate(s) {
			return
		}
		if err := pathcover.Check(s); err != nil {
			t.Fatal(err)
		}
	}
	t.Error("rotate kept making progress")
}

func TestBfsLine(t *testing.T) {
	// Root 0 with sons 1, 2, 3; 1 continues to 4 and 5, 2 to 6, and 3 touches 6: the line is 5-4-1-0-2-6, piece [3].
	edges := [][2]uint32{{0, 1}, {0, 2}, {0, 3}, {1, 4}, {4, 5}, {2, 6}, {3, 6}, {5, 6}}
	s := stateWith(t, 7, edges, nil, [][]uint32{{0}, {1}, {2}, {3}, {4}, {5}, {6}})
	s.Root = 0

	if !bfsLine(s) {
		t.Fatal("bfsLine did nothing on an empty line")
	}
	if err := pathcover.Check(s); err != nil {
		t.Fatal(err)
	}
	if want := []uint32{5, 4, 1, 0, 2, 6}; !slices.Equal(s.Line, want) {
		t.Errorf("line %v, want %v", s.Line, want)
	}
	if bfsLine(s) {
		t.Error("bfsLine ran again on a line that already exists")
	}
}

func TestFarthestRoot(t *testing.T) {
	// On the cycle 0..7, 4 is farthest from 0; from {0, 4}, 2 and 6 are both 2 away and the lower label wins.
	s := testgraphs.FreshState(t, 8, testgraphs.Cycle(8))
	dist := []uint32{9, 9, 9, 9, 9, 9, 9, 9}

	for _, want := range []uint32{4, 2} {
		next, ok := farthestRoot(s, dist)
		if !ok || next != want {
			t.Fatalf("next root %d (ok %v), want %d", next, ok, want)
		}
		s.Root = next
	}
}
