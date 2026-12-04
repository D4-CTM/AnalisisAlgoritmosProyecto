package bfs

import (
	"backend/lib/graph"
	"fmt"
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
