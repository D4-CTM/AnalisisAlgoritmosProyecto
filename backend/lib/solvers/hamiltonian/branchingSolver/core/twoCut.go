package core

import (
	"backend/lib/solvers/hamiltonian/branchingSolver/utilities"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
)

// twoCut looks for pairs {a, b} whose removal disconnects the graph. A Hamiltonian cycle passes a and b once each, so
// it crosses between at most two sides:
//   - 3 or more sides prove there is no cycle;
//   - with 2 sides the cycle goes from a to b through one side and back through the other, so it never uses the edge
//     a-b, which is removed.
//
// It finds the pairs whose cut separates a DFS subtree (Hopcroft and Tarjan's type-1 pairs): the son r of b whose
// subtree reaches above b at exactly one vertex a. Pairs cutting a stretch of a tree path (type 2) are not searched.
func twoCut(s *pathcover.State) bool {
	if s.N < 4 {
		return false
	}

	lp := utilities.NewLowpoints(s, 0)
	if !lp.Reached() {
		return false
	}

	changed := false
	checked := map[[2]uint32]bool{}
	for _, r := range lp.Order[1:] {
		b := lp.Parent[r]
		if lp.Low1[r] >= lp.Num[b] || lp.Low2[r] < lp.Num[b] || int(lp.Size[r])+2 >= s.N {
			continue
		}

		a := lp.Order[lp.Low1[r]]
		if checked[[2]uint32{a, b}] {
			continue
		}
		checked[[2]uint32{a, b}] = true

		sides, ok := countSides(s, a, b)
		if !ok {
			return changed
		}
		if sides >= 3 || (sides == 2 && s.Forced[a].Has(b)) {
			s.Status = pathcover.ProvenNone
			return true
		}
		if sides == 2 && s.HasEdge(a, b) {
			s.RemoveEdge(a, b)
			changed = true
		}
	}

	return changed
}

// countSides counts the connected pieces the graph falls into without a and b. It reports false when the run was
// cancelled midway.
func countSides(s *pathcover.State, a, b uint32) (int, bool) {
	seen := make([]bool, s.N)
	seen[a], seen[b] = true, true

	sides := 0
	for start := range uint32(s.N) {
		if seen[start] {
			continue
		}

		sides++
		seen[start] = true
		queue := []uint32{start}
		for len(queue) > 0 {
			if !s.Tick() {
				return 0, false
			}

			v := queue[0]
			queue = queue[1:]
			for u := range s.Adj[v].All() {
				if !seen[u] {
					seen[u] = true
					queue = append(queue, u)
				}
			}
		}
	}

	return sides, true
}
