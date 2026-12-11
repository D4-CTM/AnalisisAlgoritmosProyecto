package core

import (
	"backend/lib/solvers/hamiltonian/branchingSolver/utilities"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
)

// cutVertex proves there is no Hamiltonian cycle when the graph is disconnected or has a cut vertex: a cycle through
// every vertex stays connected after removing any one of them. It only ever settles the answer, never changes the graph.
// On the DFS tree a vertex cuts the graph when it is the root with two or more sons, or any other vertex b with a son
// whose subtree reaches nothing above b.
func cutVertex(s *pathcover.State) bool {
	if s.N == 0 {
		return false
	}

	lp := utilities.NewLowpoints(s, 0)
	cut := !lp.Reached()

	root, rootSons := lp.Order[0], 0
	for _, r := range lp.Order[1:] {
		b := lp.Parent[r]
		if b == root {
			rootSons++
		} else if lp.Low1[r] >= lp.Num[b] {
			cut = true
		}
	}

	if cut || rootSons > 1 {
		s.Status = pathcover.ProvenNone
		return true
	}

	return false
}
