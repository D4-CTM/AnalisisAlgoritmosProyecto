package bfs

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"iter"
	"slices"
)

type BfsTree struct {
	// Metadata
	VertCount, Root uint32
	// Holds the direct sons of vertex `n`
	Sons [][]uint32
	// Holds all vertices found at level `n`
	Level [][]uint32
	// Holds all the adjacent vertices (including the direct parent) of vertex `n`
	Adjacents [][]uint32
	// Holds the level in which a vertex is found
	VertDepth []uint32
}

// CreateBfsTree runs a BFS over `g` starting at `root`.
//
// req: minimum required edges per vertex. Stops early with an error if a reached vertex has `req` edges or fewer (-1 disables it).
//
// errorOnDisjointed: return an error when some vertex isn't reachable from `root`.
func CreateBfsTree(g graph.Graph, root uint32, req int, errorOnDisjointed bool) (*BfsTree, error) {
	vertCount := g.Vertices()

	if root >= vertCount {
		return nil, fmt.Errorf("Vertex #%d (the selected root) doesn't exist. Graph only contains %d vertices", root, vertCount)
	}

	bt := BfsTree{
		VertCount: vertCount,
		Root:      root,
		Sons:      make([][]uint32, vertCount),
		Level:     [][]uint32{{root}},
		Adjacents: make([][]uint32, vertCount),
		VertDepth: make([]uint32, vertCount),
	}

	// Every vertex enters the queue once, so a fixed-capacity slice plus a read index is enough.
	q := make([]uint32, 0, vertCount)
	q = append(q, root)
	visited := make([]bool, vertCount)
	visited[root] = true

	for head := 0; head < len(q); head++ {
		itm := q[head]

		it, err := g.UnweightedNeighboors(itm, req)
		if err != nil {
			return nil, err
		}

		level := bt.VertDepth[itm]
		for idx := range it {
			if !visited[idx] {
				q = append(q, idx)
				visited[idx] = true

				if int(level+1) == len(bt.Level) {
					bt.Level = append(bt.Level, nil)
				}

				bt.Level[level+1] = append(bt.Level[level+1], idx)
				bt.VertDepth[idx] = level + 1
				bt.Sons[itm] = append(bt.Sons[itm], idx)
			}

			bt.Adjacents[itm] = append(bt.Adjacents[itm], idx)
		}
	}

	// len(q) is the number of reached vertices: nothing is ever removed from it.
	if errorOnDisjointed && uint32(len(q)) != vertCount {
		return nil, fmt.Errorf("Disconnected graph, not every vertex is reachable")
	}

	return &bt, nil
}

// Yields every parent/son link, parents in BFS order (level by level).
// Created by claude.
func (bt *BfsTree) TreeEdges() iter.Seq2[uint32, uint32] {
	return func(yield func(uint32, uint32) bool) {
		for _, level := range bt.Level {
			for _, parent := range level {
				for _, son := range bt.Sons[parent] {
					if !yield(parent, son) {
						return
					}
				}
			}
		}
	}
}

// Yields every graph edge that isn't part of the tree (each undirected edge once, u < v).
// Both ends are always reached vertices, since Adjacents is only filled for those.
// Created by claude.
func (bt *BfsTree) CrossEdges() iter.Seq2[uint32, uint32] {
	return func(yield func(uint32, uint32) bool) {
		for _, level := range bt.Level {
			for _, u := range level {
				for _, v := range bt.Adjacents[u] {
					if u < v && !bt.isTreeEdge(u, v) {
						if !yield(u, v) {
							return
						}
					}
				}
			}
		}
	}
}

// Reports whether (u, v) is a parent/son link. In a BFS tree a son is always exactly one level below its parent.
// Created by claude.
func (bt *BfsTree) isTreeEdge(u, v uint32) bool {
	parent, son := u, v
	if bt.VertDepth[u] > bt.VertDepth[v] {
		parent, son = v, u
	}

	if bt.VertDepth[son] != bt.VertDepth[parent]+1 {
		return false
	}

	return slices.Contains(bt.Sons[parent], son)
}
