package core_test

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"slices"
	"testing"
)

func TestCutStretch(t *testing.T) {
	s := testgraphs.StateWith(t, 7, pathEdges, []uint32{0}, [][]uint32{{1, 2, 3}, {4, 5, 6}})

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
	s := testgraphs.StateWith(t, 7, pathEdges, []uint32{0}, [][]uint32{{1, 2, 3, 4, 5, 6}})

	taken := s.CutStretch(0, 3, 2)
	if !slices.Equal(taken, []uint32{4, 3}) {
		t.Errorf("took %v, want [4 3]", taken)
	}
	if len(s.Pieces) != 2 || !slices.Equal(s.Pieces[0], []uint32{1, 2}) || !slices.Equal(s.Pieces[1], []uint32{5, 6}) {
		t.Errorf("left %v, want [[1 2] [5 6]]", s.Pieces)
	}
	if s.PieceOf[5] != 1 || s.PieceOf[2] != 0 || s.PieceOf[4] != core.NoIndex {
		t.Errorf("pieceOf %v", s.PieceOf)
	}
	if s.Pos[5] != 0 || s.Pos[6] != 1 || s.Pos[2] != 1 {
		t.Errorf("pos %v: the right side should be renumbered from 0, the left side kept", s.Pos)
	}
}
