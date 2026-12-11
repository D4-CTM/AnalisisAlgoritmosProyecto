// Package utilities holds what the branching solver's stages compute on demand and drop afterwards: the BFS chains
// the starting line comes from, the DFS lowpoints the cut checks read, and the exact searches the windows run. Nothing
// here is kept up to date between calls.
package utilities

import (
	"backend/lib/structures/bfs"
	"slices"
)

// Heights returns, for each reached vertex, how many vertices the longest downward path from it holds (1 for a leaf).
// Unreached vertices get 0.
func Heights(b *bfs.BfsTree) []uint32 {
	heights := make([]uint32, len(b.Parent))
	// Reverse BFS order visits every son before its parent.
	for i := len(b.Order) - 1; i >= 0; i-- {
		v := b.Order[i]
		heights[v] = 1
		for _, son := range b.Sons[v] {
			heights[v] = max(heights[v], heights[son]+1)
		}
	}

	return heights
}

// DeepestSon returns the son of v with the greatest height, the first one on a tie, and false when v is a leaf.
func DeepestSon(b *bfs.BfsTree, heights []uint32, v uint32) (uint32, bool) {
	best, found := uint32(0), false
	for _, son := range b.Sons[v] {
		if !found || heights[son] > heights[best] {
			best, found = son, true
		}
	}

	return best, found
}

// ChainFrom returns v followed by its deepest son, that son's deepest son, and so on down to a leaf.
func ChainFrom(b *bfs.BfsTree, heights []uint32, v uint32) []uint32 {
	chain := []uint32{v}
	for son, ok := DeepestSon(b, heights, v); ok; son, ok = DeepestSon(b, heights, son) {
		chain = append(chain, son)
	}

	return chain
}

// LineAndChains splits the tree into paths. The line runs down the root's deepest branch, through the root and down
// its second deepest one, so it is the longest path through the root. Every other vertex lands in a chain that follows
// deepest sons from where it leaves its parent's path; unreached vertices are chains of one vertex.
func LineAndChains(b *bfs.BfsTree) (line []uint32, chains [][]uint32) {
	heights := Heights(b)
	used := make([]bool, len(b.Parent))

	sons := slices.Clone(b.Sons[b.Root])
	// Stable, so equal heights keep the BFS order.
	slices.SortStableFunc(sons, func(x, y uint32) int { return int(heights[y]) - int(heights[x]) })

	if len(sons) > 0 {
		line = ChainFrom(b, heights, sons[0])
		slices.Reverse(line)
	}
	line = append(line, b.Root)
	if len(sons) > 1 {
		line = append(line, ChainFrom(b, heights, sons[1])...)
	}
	for _, v := range line {
		used[v] = true
	}

	// In BFS order a chain's first vertex comes before the rest of it, so every unused vertex starts a chain.
	for _, v := range b.Order {
		if used[v] {
			continue
		}

		chain := ChainFrom(b, heights, v)
		for _, u := range chain {
			used[u] = true
		}
		chains = append(chains, chain)
	}
	for v, ok := range used {
		if !ok {
			chains = append(chains, []uint32{uint32(v)})
		}
	}

	return line, chains
}
