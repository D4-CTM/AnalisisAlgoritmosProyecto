package core

import pathcover "backend/lib/solvers/hamiltonian/pathCover/core"

// indexRange is the lowest and highest index, within one piece, of the vertices adjacent to a line vertex.
type indexRange struct {
	lo, hi int
}

// take inserts a stretch of a piece between two consecutive line vertices that touch its two ends, which lengthens
// the line inside instead of at its ends. Among all such stretches it takes the longest; what is left of the piece
// stays as pieces. One call reads each line vertex's neighbours twice, so it costs O(m), not O(n²).
func take(s *pathcover.State) bool {
	bestGain, bestPiece, bestFrom, bestTo, bestGap := 0, pathcover.NoIndex, 0, 0, 0
	reach := map[int32]indexRange{}

	for gap := 0; gap+1 < len(s.Line); gap++ {
		// For every piece next to Line[gap+1]: the lowest and highest index of its vertices that touch it.
		clear(reach)
		for u := range s.Adj[s.Line[gap+1]].All() {
			p := s.PieceOf[u]
			if p == pathcover.NoIndex {
				continue
			}
			j := int(s.Pos[u])
			r, seen := reach[p]
			if !seen {
				r = indexRange{j, j}
			}
			reach[p] = indexRange{min(r.lo, j), max(r.hi, j)}
		}
		if len(reach) == 0 {
			continue
		}

		// A neighbour of Line[gap] in one of those pieces starts a stretch that can finish next to Line[gap+1], at
		// whichever of lo and hi is farther. Keep the longest.
		for u := range s.Adj[s.Line[gap]].All() {
			r, ok := reach[s.PieceOf[u]]
			if s.PieceOf[u] == pathcover.NoIndex || !ok {
				continue
			}

			from := int(s.Pos[u])
			to := r.lo
			if from-r.lo < r.hi-from {
				to = r.hi
			}
			if gain := max(to-from, from-to) + 1; gain > bestGain {
				bestGain, bestPiece, bestFrom, bestTo, bestGap = gain, s.PieceOf[u], from, to, gap
			}
		}
	}
	if bestGain == 0 {
		return false
	}

	s.InsertLine(bestGap+1, s.CutStretch(bestPiece, bestFrom, bestTo))
	return true
}
