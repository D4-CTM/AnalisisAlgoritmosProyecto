package share

import "slices"

// AppendLine puts vs at the tail of the line, in order. The caller has already taken them out of their pieces.
func (s *State) AppendLine(vs []uint32) {
	for _, v := range vs {
		s.Pos[v] = int32(len(s.Line))
		s.PieceOf[v] = NoIndex
		s.Line = append(s.Line, v)
	}
}

// InsertLine puts vs on the line right before index at, in order, and updates Pos for every vertex that moved.
func (s *State) InsertLine(at int, vs []uint32) {
	s.Line = slices.Insert(s.Line, at, vs...)
	for k := at; k < len(s.Line); k++ {
		s.Pos[s.Line[k]] = int32(k)
		s.PieceOf[s.Line[k]] = NoIndex
	}
}

// ReverseLine reverses Line[i..j], both ends included, and updates Pos for the vertices that moved.
func (s *State) ReverseLine(i, j int) {
	for a, b := i, j; a < b; a, b = a+1, b-1 {
		s.Line[a], s.Line[b] = s.Line[b], s.Line[a]
	}
	for k := i; k <= j; k++ {
		s.Pos[s.Line[k]] = int32(k)
	}
}

// CutStretch takes out of piece p the vertices from its index from to its index to, both included, and returns them
// in that order (reversed when from > to). What is left on either side stays as pieces; an emptied piece is removed.
func (s *State) CutStretch(p int32, from, to int) []uint32 {
	piece := s.Pieces[p]
	lo, hi := min(from, to), max(from, to)

	taken := slices.Clone(piece[lo : hi+1])
	if from > to {
		slices.Reverse(taken)
	}
	for _, v := range taken {
		s.PieceOf[v] = NoIndex
	}

	// Clones, so a later append to one side can't write over the other. The left side keeps its indexes.
	left, right := slices.Clone(piece[:lo]), slices.Clone(piece[hi+1:])
	switch {
	case len(left) > 0 && len(right) > 0:
		s.Pieces[p] = left
		s.AddPiece(right)
	case len(left) > 0:
		s.Pieces[p] = left
	case len(right) > 0:
		s.SetPiece(p, right)
	default:
		s.RemovePiece(p)
	}

	return taken
}

// AddPiece appends piece as a new piece.
func (s *State) AddPiece(piece []uint32) {
	s.Pieces = append(s.Pieces, nil)
	s.SetPiece(int32(len(s.Pieces)-1), piece)
}

// SetPiece stores piece in slot p and points PieceOf and Pos of its vertices there.
func (s *State) SetPiece(p int32, piece []uint32) {
	s.Pieces[p] = piece
	for j, v := range piece {
		s.PieceOf[v] = p
		s.Pos[v] = int32(j)
	}
}

// RemovePiece deletes piece p by moving the last piece into its slot, so no other piece index changes; the moved
// piece keeps its order, so Pos stays right.
func (s *State) RemovePiece(p int32) {
	last := int32(len(s.Pieces) - 1)
	if p != last {
		s.Pieces[p] = s.Pieces[last]
		for _, v := range s.Pieces[p] {
			s.PieceOf[v] = p
		}
	}

	s.Pieces = s.Pieces[:last]
}

// HasOffLineNeighbour reports whether v touches a vertex that is not on the line.
func (s *State) HasOffLineNeighbour(v uint32) bool {
	for u := range s.Adj[v].All() {
		if s.PieceOf[u] != NoIndex {
			return true
		}
	}

	return false
}

// SpliceLine replaces Line[lo..hi] with path, which holds those line vertices plus whole pieces in any order. The
// pieces it takes are removed, and Pos is rewritten from lo on.
func (s *State) SpliceLine(lo, hi int, path []uint32) {
	var taken []int32
	for _, v := range path {
		if p := s.PieceOf[v]; p != NoIndex && !slices.Contains(taken, p) {
			taken = append(taken, p)
		}
	}
	// From the highest index down, so moving the last piece into a freed slot never moves one still to remove.
	slices.Sort(taken)
	for i := len(taken) - 1; i >= 0; i-- {
		s.RemovePiece(taken[i])
	}

	tail := slices.Clone(s.Line[hi+1:])
	s.Line = append(append(s.Line[:lo], path...), tail...)
	for k := lo; k < len(s.Line); k++ {
		s.Pos[s.Line[k]] = int32(k)
		s.PieceOf[s.Line[k]] = NoIndex
	}
}
