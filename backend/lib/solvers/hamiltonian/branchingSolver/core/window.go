package core

import (
	"backend/lib/solvers/hamiltonian/branchingSolver/utilities"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"slices"
)

// window repairs the line where the cheaper stages got stuck. For each piece it builds a window: the piece, the line
// stretch around where it attaches, and other pieces touching that stretch. An exact search then looks for a path
// through all of them between the stretch's ends; a line end of the stretch may move. Each piece gets a window of
// MaxDfsWindow vertices first, which backtracking settles cheaply, then one of MaxHeldKarpWindow. The first path found
// replaces the stretch, so the line grows by every piece the window held.
func window(s *pathcover.State) bool {
	for p := range s.Pieces {
		if s.Stopped() {
			return false
		}
		if placePiece(s, p, utilities.MaxDfsWindow, false) || placePiece(s, p, utilities.MaxHeldKarpWindow, false) {
			return true
		}
	}

	return false
}

// placePiece builds the window of piece p, at most size vertices, searches it and, on success, splices the path into
// the line. With reach, the window also takes in pieces touching the pieces already in it, not only the stretch.
func placePiece(s *pathcover.State, p, size int, reach bool) bool {
	last := len(s.Line) - 1
	piece := s.Pieces[p]
	room := size - len(piece)
	if last < 0 || room < 2 {
		return false
	}

	// 1. Where the piece attaches: a line neighbour of its two ends, else of its inner vertices.
	at := -1
	for _, v := range append([]uint32{piece[0], piece[len(piece)-1]}, piece...) {
		for u := range s.Adj[v].All() {
			if s.PieceOf[u] == pathcover.NoIndex {
				at = int(s.Pos[u])
				break
			}
		}
		if at >= 0 {
			break
		}
	}
	if at < 0 {
		return false
	}

	// 2. The window: half the room goes to the line stretch at first, other pieces touching it fill what they can
	// (with reach, then pieces touching those), and the stretch then grows over the rest.
	offLine := slices.Clone(piece)
	lo, hi := centredStretch(len(s.Line), at, max(2, room/2))
	taken := []int32{int32(p)}
	takeTouching := func(v uint32) {
		for u := range s.Adj[v].All() {
			q := s.PieceOf[u]
			if q == pathcover.NoIndex || slices.Contains(taken, q) || len(offLine)+len(s.Pieces[q])+(hi-lo+1) > size {
				continue
			}
			taken = append(taken, q)
			offLine = append(offLine, s.Pieces[q]...)
		}
	}
	for k := lo; k <= hi; k++ {
		takeTouching(s.Line[k])
	}
	if reach {
		before := len(taken)
		for i := 0; i < len(offLine); i++ {
			takeTouching(offLine[i])
		}
		if len(taken) == before {
			return false
		}
	}
	lo, hi = centredStretch(len(s.Line), at, size-len(offLine))

	// 3. The exact search: a path through Line[lo..hi] and offLine that keeps the stretch's inner ends, Line[lo]
	// unless it is the head and Line[hi] unless it is the tail. A stretch at the head is searched reversed, so
	// its fixed end comes first.
	reversed := lo == 0 && hi < last
	stretch := slices.Clone(s.Line[lo : hi+1])
	if reversed {
		slices.Reverse(stretch)
	}
	vertices := append(stretch, offLine...)
	ends := uint32(1)<<len(vertices) - 1
	if lo > 0 && hi < last {
		ends = 1 << (len(stretch) - 1)
	}

	path, ok := utilities.WindowPath(s, vertices, ends)
	if !ok {
		return false
	}
	if reversed {
		slices.Reverse(path)
	}

	// 4. The path replaces the stretch.
	s.SpliceLine(lo, hi, path)
	return true
}

// centredStretch returns the stretch of span line vertices (fewer when the line is shorter) as close to centred on
// at as the line's ends allow.
func centredStretch(lineLen, at, span int) (lo, hi int) {
	span = min(span, lineLen)
	lo = min(max(at-span/2, 0), lineLen-span)
	return lo, lo + span - 1
}
