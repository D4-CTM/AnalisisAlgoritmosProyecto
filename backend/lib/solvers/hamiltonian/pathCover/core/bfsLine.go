package core

import (
	"backend/lib/structures/bfs"
	"iter"
)

// BfsLine builds the starting line from a BFS tree rooted at the root: the longest path through the root becomes the
// line and the rest of the tree, cut at every fork, becomes the pieces. It runs once, on an empty line; the tree is
// thrown away afterwards, so nothing in it needs keeping up to date.
func BfsLine(s *State) bool {
	if len(s.Line) > 0 {
		return false
	}

	tree, err := bfs.Build(uint32(s.N), s.Root, func(v uint32) iter.Seq[uint32] { return s.Adj[v].All() })
	if err != nil {
		return false
	}

	s.Line, s.Pieces = LineAndChains(tree)
	s.Reindex()
	s.Moved("bfsLine")
	return true
}

// DfsLine is BfsLine on a DFS tree instead of a BFS tree: the same longest path through the root becomes the line and
// the same deepest-son chains the pieces, so the two differ only in the tree. Sons go in label order, and Order is the
// preorder, which LineAndChains reads like the BFS order: every vertex after its parent.
//
// Function created by claude
func DfsLine(s *State) bool {
	if len(s.Line) > 0 {
		return false
	}

	n := uint32(s.N)
	tree := &bfs.BfsTree{Root: s.Root, Parent: make([]uint32, n), Sons: make([][]uint32, n), Depth: make([]uint32, n)}
	for v := range tree.Parent {
		tree.Parent[v] = bfs.NO_PARENT
	}
	seen := make([]bool, n)
	var visit func(v uint32)
	visit = func(v uint32) {
		seen[v] = true
		tree.Order = append(tree.Order, v)
		for u := range s.Adj[v].All() {
			if !seen[u] {
				tree.Parent[u] = v
				tree.Sons[v] = append(tree.Sons[v], u)
				tree.Depth[u] = tree.Depth[v] + 1
				visit(u)
			}
		}
	}
	visit(s.Root)

	s.Line, s.Pieces = LineAndChains(tree)
	s.Reindex()
	s.Moved("dfsLine")
	return true
}
