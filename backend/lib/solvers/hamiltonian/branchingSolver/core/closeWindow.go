package core

import (
	"backend/lib/solvers/hamiltonian/branchingSolver/utilities"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"slices"
)

// closeWindow closes a line that holds every vertex but whose ends don't touch. Its window is the line's first and last
// stretches, at most MaxHeldKarpWindow vertices together, which the cycle may reorder freely. The exact search looks
// for a path through them that starts next to the middle stretch's tail and ends next to its head; the middle plus that
// path is a Hamiltonian cycle. A line short enough to fit whole is searched as a cycle.
func closeWindow(s *pathcover.State) bool {
	if len(s.Pieces) > 0 || len(s.Line) < 3 {
		return false
	}

	size := min(len(s.Line), utilities.MaxHeldKarpWindow)
	head := size / 2
	tailStart := len(s.Line) - (size - head)
	middle := slices.Clone(s.Line[head:tailStart])

	// Line[tailStart] follows the middle's tail and starts the path; with no middle the path closes on itself.
	vertices := append(slices.Clone(s.Line[tailStart:]), s.Line[:head]...)
	joinTo := vertices[0]
	if len(middle) > 0 {
		joinTo = middle[0]
	}

	var ends uint32
	for i, v := range vertices {
		if s.HasEdge(v, joinTo) && v != joinTo {
			ends |= 1 << i
		}
	}

	path, ok := utilities.WindowPath(s, vertices, ends)
	if !ok {
		return false
	}

	s.Line = append(middle, path...)
	s.Reindex()
	return true
}
