// Package bfs builds breadth-first search trees. A tree is a snapshot: once built, none of its fields change.
// Anything a solver needs on top of it (heights, chains, lines) is computed from it, not stored in it.
package bfs

import (
	"backend/lib/structures/graphs/graph"
	"cmp"
	"fmt"
	"iter"
	"math"
)

// Parent of the root and of every vertex the BFS didn't reach.
const NO_PARENT = math.MaxUint32

// A breadth-first search tree.
type BfsTree struct {
	Root uint32
	// Parent of each vertex: the first neighbour the BFS reached it from. NO_PARENT for the root and unreached vertices.
	Parent []uint32
	// Sons of each vertex, in the order the BFS found them.
	Sons [][]uint32
	// Depth of each reached vertex: its distance from the root. For drawing the tree; solvers don't rely on it.
	Depth []uint32
	// Cross edges of each reached vertex: its neighbours that are neither its parent nor its sons. For drawing the
	// tree; solvers don't rely on it.
	Cross [][]uint32
	// The reached vertices in the order the BFS reached them; shorter than the vertex count when the graph is disconnected.
	Order []uint32
}

// Reports whether every vertex was reached from the root.
func (b *BfsTree) Spanning() bool {
	return len(b.Order) == len(b.Parent)
}

// Returns the reached vertices grouped by depth, each level in BFS order.
func (b *BfsTree) Levels() [][]uint32 {
	var levels [][]uint32
	for _, v := range b.Order {
		d := b.Depth[v]
		if int(d) == len(levels) {
			levels = append(levels, nil)
		}
		levels[d] = append(levels[d], v)
	}

	return levels
}

// Runs a BFS from `root` over `n` vertices, reading the neighbours of each vertex from `neighbours`.
// Sons keep the order `neighbours` yields them in, so a sorted iterator gives a deterministic tree.
func Build(n, root uint32, neighbours func(v uint32) iter.Seq[uint32]) (*BfsTree, error) {
	if root >= n {
		return nil, fmt.Errorf("Vertex #%d (the selected root) doesn't exist. Graph only contains %d vertices", root, n)
	}

	b := &BfsTree{
		Root:   root,
		Parent: make([]uint32, n),
		Sons:   make([][]uint32, n),
		Depth:  make([]uint32, n),
		Cross:  make([][]uint32, n),
		Order:  make([]uint32, 0, n),
	}
	for v := range b.Parent {
		b.Parent[v] = NO_PARENT
	}

	visited := make([]bool, n)
	visited[root] = true
	b.Order = append(b.Order, root)

	// Order doubles as the queue: every vertex enters it once.
	for head := 0; head < len(b.Order); head++ {
		v := b.Order[head]
		for u := range neighbours(v) {
			if visited[u] {
				if u != b.Parent[v] {
					b.Cross[v] = append(b.Cross[v], u)
				}
				continue
			}

			visited[u] = true
			b.Parent[u] = v
			b.Depth[u] = b.Depth[v] + 1
			b.Sons[v] = append(b.Sons[v], u)
			b.Order = append(b.Order, u)
		}
	}

	return b, nil
}

// Runs a BFS over `g` from `root`, taking each vertex's neighbours in the order `g` lists them.
//
// req: minimum required edges per vertex. Fails if a reached vertex has `req` edges or fewer (-1 disables it).
//
// errorOnDisjointed: fail when some vertex isn't reachable from `root`.
func CreateBfsTree(g graph.Graph, root uint32, req int, errorOnDisjointed bool) (*BfsTree, error) {
	var readErr error
	b, err := Build(g.Vertices(), root, func(v uint32) iter.Seq[uint32] {
		it, _, err := g.UnweightedNeighboors(v, req)
		if err != nil {
			readErr = cmp.Or(readErr, err)
			return func(func(uint32) bool) {}
		}

		return it
	})
	if err := cmp.Or(err, readErr); err != nil {
		return nil, err
	}

	if errorOnDisjointed && !b.Spanning() {
		return nil, fmt.Errorf("Disconnected graph, not every vertex is reachable")
	}

	return b, nil
}
