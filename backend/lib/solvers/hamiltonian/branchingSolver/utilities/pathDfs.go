package utilities

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"math/bits"
)

// pathDfs is the backtracking search for small windows. Before each step it checks that every unvisited vertex can
// still be passed through: it needs two ways in and out among the unvisited vertices and the current one, or one when
// it may end the path. A vertex that has lost them cuts the branch at once.
func pathDfs(s *pathcover.State, w windowGraph, ends uint32) ([]int, bool) {
	full := uint32(1)<<len(w.adj) - 1
	path := []int{0}

	var search func(cur int, visited uint32) bool
	search = func(cur int, visited uint32) bool {
		if !s.Tick() {
			return false
		}
		if visited == full {
			return ends&(1<<cur) != 0
		}
		if stranded(w, full, visited, cur, ends) {
			return false
		}

		for next := w.adj[cur] &^ visited; next != 0; next &= next - 1 {
			u := bits.TrailingZeros32(next)
			path = append(path, u)
			if search(u, visited|1<<u) {
				return true
			}
			path = path[:len(path)-1]
		}

		return false
	}

	if !search(0, 1) {
		return nil, false
	}

	return path, true
}

// stranded reports whether some unvisited vertex has fewer ways in and out left than a path through it needs.
func stranded(w windowGraph, full, visited uint32, cur int, ends uint32) bool {
	open := full&^visited | 1<<cur
	for rest := full &^ visited; rest != 0; rest &= rest - 1 {
		v := bits.TrailingZeros32(rest)
		need := 2
		if ends&(1<<v) != 0 {
			need = 1
		}
		if bits.OnesCount32(w.adj[v]&open) < need {
			return true
		}
	}

	return false
}
