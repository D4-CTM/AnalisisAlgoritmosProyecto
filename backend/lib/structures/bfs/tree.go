package bfs

import (
	o "backend/lib/optional"
	"backend/lib/structures/graphs/graph"
	"fmt"
	"iter"
	"slices"
)

type VertFamily struct {
	Parent o.Optional[uint32]
	Son    o.Optional[uint32]
}

type BfsTree struct {
	// Metadata
	VertCount, Root uint32
	// Holds the direct sons of vertex `n`
	Sons [][]uint32
	// Hold the parent of vertex `n`
	Parent []uint32
	// Holds the cross edges of vertex `n`: its neighbours that aren't its parent nor its sons
	Cross [][]uint32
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
	// Holds the last vertex of each branch. Set by the BFS only: moves don't keep it
	BranchTail []uint32
	// Holds the first vertex of each branch. The root heads branch 0.
	BranchHead []uint32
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
		VertCount:  vertCount,
		Root:       root,
		Sons:       make([][]uint32, vertCount),
		Parent:     make([]uint32, vertCount),
		Cross:      make([][]uint32, vertCount),
		Level:      [][]uint32{{root}},
		VertDepth:  make([]uint32, vertCount),
		VertBranch: make([]uint32, vertCount),
		// Branch 0 (the root's chain) is its own parent and the root is its head. Its tail is set once its end is found.
		BranchParent: []uint32{0},
		BranchTail:   []uint32{root},
		BranchHead:   []uint32{root},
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
			} else if idx != bt.Parent[itm] {
				// Visited and not the parent: a cross edge
				bt.Cross[itm] = append(bt.Cross[itm], idx)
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
// Function created by claude
func (bt *BfsTree) assignBranches(v uint32) {
	sons := bt.Sons[v]
	parent := bt.VertBranch[v]

	if len(sons) == 1 {
		bt.VertBranch[sons[0]] = parent
		return
	}

	// v has no sons or more than one: its branch ends here.
	bt.BranchTail[parent] = v
	for _, s := range sons {
		id := uint32(len(bt.BranchParent))
		bt.BranchParent = append(bt.BranchParent, parent)
		bt.BranchTail = append(bt.BranchTail, s)
		bt.BranchHead = append(bt.BranchHead, s)
		bt.VertBranch[s] = id
	}
}

// Opens a new branch headed by `head` and returns its id. Its vertices are labeled by the caller
// Function created by claude
func (bt *BfsTree) NewBranch(head uint32) uint32 {
	id := uint32(len(bt.BranchParent))
	bt.BranchParent = append(bt.BranchParent, id)
	bt.BranchTail = append(bt.BranchTail, head)
	bt.BranchHead = append(bt.BranchHead, head)
	return id
}

func (bt *BfsTree) SonsOf(v uint32) ([]uint32, error) {
	if v >= bt.VertCount {
		return nil, fmt.Errorf("vertex #%d doesn't exist", v)
	}
	return bt.Sons[v], nil
}

// Yields `v` and every vertex below it through only sons, ending at a leaf or a fork
func (bt *BfsTree) ChainFrom(v *uint32) (iter.Seq[uint32], error) {
	if *v >= bt.VertCount {
		return nil, fmt.Errorf("vertex #%d doesn't exist", *v)
	}

	return func(yield func(uint32) bool) {
		for {
			if !yield(*v) || len(bt.Sons[*v]) != 1 {
				return
			}
			*v = bt.Sons[*v][0]
		}
	}, nil
}

// Yields every neighbour of `v` in another branch, through tree or cross edges
func (bt *BfsTree) OtherBranchNeighbours(v uint32) (iter.Seq[uint32], error) {
	if v >= bt.VertCount {
		return nil, fmt.Errorf("vertex #%d doesn't exist", v)
	}

	return func(yield func(uint32) bool) {
		branch := bt.VertBranch[v]
		other := func(n uint32) bool {
			return bt.VertBranch[n] == branch || yield(n)
		}

		if v != bt.Root && !other(bt.Parent[v]) {
			return
		}
		for _, n := range bt.Sons[v] {
			if !other(n) {
				return
			}
		}
		for _, n := range bt.Cross[v] {
			if !other(n) {
				return
			}
		}
	}, nil
}

// Gets the Parent and Son of 'v' inside its own branch. Empty at the branch's head and tail
func (bt *BfsTree) FamilyOf(v uint32) (VertFamily, error) {
	vf := VertFamily{
		Parent: o.Empty[uint32](),
		Son:    o.Empty[uint32](),
	}

	if v >= bt.VertCount {
		return vf, fmt.Errorf("vertex #%d doesn't exist", v)
	}

	if v != bt.Root && bt.VertBranch[bt.Parent[v]] == bt.VertBranch[v] {
		vf.Parent = o.Of(bt.Parent[v])
	}

	if len(bt.Sons[v]) == 1 {
		vf.Son = o.Of(bt.Sons[v][0])
	}

	return vf, nil
}

// A copy of the tree. The cross lists are shared with `bt` until either changes one (AddCross and DelCross replace a
// list instead of writing in it), so a copy costs O(n) instead of O(n + m). Level is only written while the tree is
// built, so it's shared too
// Function created by claude
func (bt *BfsTree) Copy() *BfsTree {
	c := *bt
	c.Sons = cloneAll(bt.Sons)
	c.Cross = slices.Clone(bt.Cross)
	c.Parent = slices.Clone(bt.Parent)
	c.VertDepth = slices.Clone(bt.VertDepth)
	c.VertBranch = slices.Clone(bt.VertBranch)
	c.BranchParent = slices.Clone(bt.BranchParent)
	c.BranchTail = slices.Clone(bt.BranchTail)
	c.BranchHead = slices.Clone(bt.BranchHead)
	return &c
}

// Function created by claude
func cloneAll(s [][]uint32) [][]uint32 {
	total := 0
	for _, x := range s {
		total += len(x)
	}

	// One backing array for all of them. Each is capped at its own length, so an append moves it out instead of
	// writing over the next one
	flat := make([]uint32, 0, total)
	out := make([][]uint32, len(s))
	for i, x := range s {
		start := len(flat)
		flat = append(flat, x...)
		out[i] = flat[start:len(flat):len(flat)]
	}
	return out
}
