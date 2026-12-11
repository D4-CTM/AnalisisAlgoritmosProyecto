package core

import (
	"backend/lib/solvers/hamiltonian/branchingSolver/utilities"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/bfs"
	"iter"
)

// bfsLine builds the starting line from a BFS tree rooted at the root: the longest path through the root becomes the
// line and the rest of the tree, cut at every fork, becomes the pieces. It runs once, on an empty line; the tree is
// thrown away afterwards, so nothing in it needs keeping up to date.
func bfsLine(s *pathcover.State) bool {
	if len(s.Line) > 0 {
		return false
	}

	tree, err := bfs.Build(uint32(s.N), s.Root, func(v uint32) iter.Seq[uint32] { return s.Adj[v].All() })
	if err != nil {
		return false
	}

	s.Line, s.Pieces = utilities.LineAndChains(tree)
	s.Reindex()
	return true
}

// farthestRoot picks where the next restart starts: the vertex farthest from every root tried so far, the lowest label
// on a tie (farthest-first traversal), so the tries spread over the whole graph instead of clustering. dist holds each
// vertex's distance to the nearest root tried before s.Root; a BFS from s.Root brings it up to date. It reports false
// once every vertex has been a root, or when the BFS fails.
//
// Function created by claude
func farthestRoot(s *pathcover.State, dist []uint32) (uint32, bool) {
	tree, err := bfs.Build(uint32(s.N), s.Root, func(v uint32) iter.Seq[uint32] { return s.Adj[v].All() })
	if err != nil {
		return 0, false
	}
	for d, level := range tree.Levels() {
		for _, v := range level {
			dist[v] = min(dist[v], uint32(d))
		}
	}

	best := uint32(0)
	for v := range uint32(s.N) {
		if dist[v] > dist[best] {
			best = v
		}
	}

	return best, dist[best] > 0
}
