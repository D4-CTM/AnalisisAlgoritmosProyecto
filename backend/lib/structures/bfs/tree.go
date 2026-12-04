package bfs

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"iter"
)

type BfsTree struct {
	// The graph the tree was built from: neighbour lookups (HasNeighboor, UnweightedNeighboors, ...) go straight to it.
	graph.Graph
	// Metadata
	VertCount, Root uint32
	// Holds the direct sons of vertex `n`
	Sons [][]uint32
	// Hold the parent of vertex `n`
	Parent []uint32
	// Holds all vertices found at level `n`
	Level [][]uint32
	// Holds the level in which a vertex is found
	VertDepth []uint32
	// Holds the branch in which each vertex is found.
	// A new branch starts at every fork (a vertex with more than one son); an only son keeps its parent's branch.
	// The root's chain is branch 0.
	VertBranch []uint32
	// Holds the branch each branch forked from. Branch 0 is its own parent.
	BranchParent []uint32
	// Holds the top-level branch each branch descends from: the branches that fork off branch 0 are their own top,
	// and branch 0 is its own top. Two vertices in different top branches only meet through branch 0 or a cross edge.
	BranchTop []uint32
}

// Branches returns how many branches the tree has.
func (bt *BfsTree) Branches() uint32 {
	return uint32(len(bt.BranchParent))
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
		Graph:      g,
		VertCount:  vertCount,
		Root:       root,
		Sons:       make([][]uint32, vertCount),
		Parent:     make([]uint32, vertCount),
		Level:      [][]uint32{{root}},
		VertDepth:  make([]uint32, vertCount),
		VertBranch: make([]uint32, vertCount),
		// Branch 0 (the root's chain) is its own parent and its own top.
		BranchParent: []uint32{0},
		BranchTop:    []uint32{0},
	}

	// Every vertex enters the queue once, so a fixed-capacity slice plus a read index is enough.
	q := make([]uint32, 0, vertCount)
	q = append(q, root)
	visited := make([]bool, vertCount)
	visited[root] = true
	bt.Parent[root] = root

	for head := 0; head < len(q); head++ {
		itm := q[head]

		it, _, err := g.UnweightedNeighboors(itm, req)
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
				bt.Parent[idx] = itm
			}
		}

		// Only known once every neighbor was seen: whether itm forks or just extends its branch.
		bt.assignBranches(itm)
	}

	// len(q) is the number of reached vertices: nothing is ever removed from it.
	if errorOnDisjointed && uint32(len(q)) != vertCount {
		return nil, fmt.Errorf("Disconnected graph, not every vertex is reachable")
	}

	return &bt, nil
}

// Gives the sons of `v` their branch: an only son inherits v's branch, and with more than one son each starts a new
// branch forked from v's. Every vertex is dequeued once, so bt.Sons[v] holds exactly the sons found on this visit.
func (bt *BfsTree) assignBranches(v uint32) {
	sons := bt.Sons[v]
	parent := bt.VertBranch[v]

	if len(sons) == 1 {
		bt.VertBranch[sons[0]] = parent
		return
	}

	for _, s := range sons {
		id := uint32(len(bt.BranchParent))
		top := bt.BranchTop[parent]
		if parent == 0 {
			top = id
		}

		bt.BranchParent = append(bt.BranchParent, parent)
		bt.BranchTop = append(bt.BranchTop, top)
		bt.VertBranch[s] = id
	}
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
// Both ends are always reached vertices: a neighbour of a reached vertex is reached too.
// Created by claude.
func (bt *BfsTree) CrossEdges() iter.Seq2[uint32, uint32] {
	return func(yield func(uint32, uint32) bool) {
		for _, level := range bt.Level {
			for _, u := range level {
				// req -1 disables the degree check, so this only fails for an out of range vertex, which u never is.
				it, _, err := bt.UnweightedNeighboors(u, -1)
				if err != nil {
					return
				}
				for v := range it {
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

// Reports whether (u, v) is a parent/son link.
// Created by claude.
func (bt *BfsTree) isTreeEdge(u, v uint32) bool {
	return bt.Parent[v] == u || bt.Parent[u] == v
}

func (bt *BfsTree) SonsOf(v uint32) ([]uint32, error) {
	if v >= uint32(len(bt.Sons)) {
		return nil, fmt.Errorf("vertex #%d doesn't exist", v)
	}
	return bt.Sons[v], nil
}
