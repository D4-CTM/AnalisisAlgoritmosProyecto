package core

import pathcover "backend/lib/solvers/hamiltonian/pathCover/core"

// extend grows the line at one of its ends with the longest off-line stretch that end touches: from the touched vertex
// to whichever end of its piece is farther. The tail is tried first. An empty line starts as the piece that holds the
// root.
func extend(s *pathcover.State) bool {
	if len(s.Line) == 0 {
		root := s.PieceOf[s.Root]
		s.AppendLine(s.CutStretch(root, 0, len(s.Pieces[root])-1))
		return true
	}

	last := len(s.Line) - 1
	p, from, to, ok := longestStretch(s, s.Line[last])
	if !ok {
		if p, from, to, ok = longestStretch(s, s.Line[0]); !ok {
			return false
		}
		// The head becomes the tail, so the stretch can be appended.
		s.ReverseLine(0, last)
	}

	s.AppendLine(s.CutStretch(p, from, to))
	return true
}

// longestStretch looks at every neighbour u of `end` that is off the line, and at the stretch from u to the farther end
// of u's piece (the last vertex on a tie). It returns the longest one as its piece p and the indexes from (u) and to
// (the far end).
func longestStretch(s *pathcover.State, end uint32) (p int32, from, to int, ok bool) {
	best := 0
	for u := range s.Adj[end].All() {
		q := s.PieceOf[u]
		if q == pathcover.NoIndex {
			continue
		}

		j, last := int(s.Pos[u]), len(s.Pieces[q])-1
		far := last
		if j > last-j {
			far = 0
		}
		if gain := max(far-j, j-far) + 1; gain > best {
			p, from, to, best = q, j, far, gain
		}
	}

	return p, from, to, best > 0
}
