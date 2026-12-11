package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"slices"
)

// give joins two pieces whose ends touch into one, so a run of off-line vertices can later enter the line whole, as
// branchPruner's piece merging did. It joins the first such pair, pieces and ends in order.
func give(s *pathcover.State) bool {
	for p := range s.Pieces {
		piece := s.Pieces[p]
		ends := []uint32{piece[0], piece[len(piece)-1]}
		if len(piece) == 1 {
			ends = ends[:1]
		}

		for _, end := range ends {
			for u := range s.Adj[end].All() {
				q := s.PieceOf[u]
				if q == pathcover.NoIndex || q == int32(p) {
					continue
				}
				other := s.Pieces[q]
				if u != other[0] && u != other[len(other)-1] {
					continue
				}

				// Glue: piece p turned to finish at `end`, then piece q turned to start at u, into slot p.
				first, second := slices.Clone(piece), slices.Clone(other)
				if first[len(first)-1] != end {
					slices.Reverse(first)
				}
				if second[0] != u {
					slices.Reverse(second)
				}
				s.SetPiece(int32(p), append(first, second...))
				s.RemovePiece(q)
				return true
			}
		}
	}

	return false
}
