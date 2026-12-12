package core

import "fmt"

// Check verifies the State invariants: symmetric edges with Forced inside Adj, every vertex exactly once across the
// line and the pieces, consecutive vertices adjacent, and Pos and PieceOf matching Line and Pieces. The tests run it
// after a stage or a whole run; the solver itself never needs it.
func Check(s *State) error {
	if len(s.Adj) != s.N || len(s.Forced) != s.N || len(s.Pos) != s.N || len(s.PieceOf) != s.N {
		return fmt.Errorf("slices sized for %d vertices: adj %d, forced %d, pos %d, pieceOf %d",
			s.N, len(s.Adj), len(s.Forced), len(s.Pos), len(s.PieceOf))
	}
	if err := checkEdges(s); err != nil {
		return err
	}
	if err := checkCover(s); err != nil {
		return err
	}
	if err := checkPath(s, s.Line); err != nil {
		return fmt.Errorf("line: %w", err)
	}
	for p, piece := range s.Pieces {
		if err := checkPath(s, piece); err != nil {
			return fmt.Errorf("piece %d: %w", p, err)
		}
	}

	return checkIndex(s)
}

// checkEdges checks that Adj is symmetric with no loops and that Forced is a symmetric subset of Adj.
func checkEdges(s *State) error {
	for v := range uint32(s.N) {
		if s.Adj[v].Has(v) {
			return fmt.Errorf("vertex %d is its own neighbour", v)
		}
		for u := range s.Adj[v].All() {
			if !s.Adj[u].Has(v) {
				return fmt.Errorf("edge %d-%d is only stored on one end", v, u)
			}
		}
		for u := range s.Forced[v].All() {
			if !s.Forced[u].Has(v) || !s.Adj[v].Has(u) {
				return fmt.Errorf("forced edge %d-%d is one-sided or not usable", v, u)
			}
		}
	}

	return nil
}

// checkCover checks that every vertex appears exactly once across the line and the pieces, and that no piece is empty.
func checkCover(s *State) error {
	seen := make([]int, s.N)
	for _, v := range s.Line {
		seen[v]++
	}
	for p, piece := range s.Pieces {
		if len(piece) == 0 {
			return fmt.Errorf("piece %d is empty", p)
		}
		for _, v := range piece {
			seen[v]++
		}
	}

	for v, times := range seen {
		if times != 1 {
			return fmt.Errorf("vertex %d appears %d times", v, times)
		}
	}

	return nil
}

// checkPath checks that consecutive vertices of path are adjacent.
func checkPath(s *State, path []uint32) error {
	for i := 1; i < len(path); i++ {
		if !s.HasEdge(path[i-1], path[i]) {
			return fmt.Errorf("%d and %d are consecutive but not adjacent", path[i-1], path[i])
		}
	}

	return nil
}

// checkIndex checks that Pos and PieceOf point back to where each vertex sits: its place on the line when PieceOf is
// NoIndex, its place in that piece otherwise.
func checkIndex(s *State) error {
	for v := range s.N {
		pos, p := int(s.Pos[v]), s.PieceOf[v]
		if p == NoIndex {
			if pos < 0 || pos >= len(s.Line) || s.Line[pos] != uint32(v) {
				return fmt.Errorf("vertex %d: pos %d is not its place on the line", v, pos)
			}
			continue
		}

		if int(p) >= len(s.Pieces) || pos < 0 || pos >= len(s.Pieces[p]) || s.Pieces[p][pos] != uint32(v) {
			return fmt.Errorf("vertex %d: pieceOf %d, pos %d is not its place in a piece", v, p, pos)
		}
	}

	return nil
}
