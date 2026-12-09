package dfs

import (
	o "backend/lib/optional"
	"backend/lib/structures/graphs/graph"
	"fmt"
	"slices"
)

type VertFamily struct {
	Father o.Optional[uint32]
	Child  o.Optional[uint32]
}

type DfsTree struct {
	Root uint32
	// Holds every neighbour of vertex `n` in the graph. Moves never change it
	Adj [][]uint32
	// Holds the tree sons of vertex `n`. The first son continues its parent's branch
	Sons [][]uint32
	// Holds the back edges of vertex `n`: its neighbours that are ancestors other than its parent.
	// Set by the DFS only: moves don't keep it
	Back [][]uint32
	// Holds the parent of vertex `n`. The root is its own parent
	Parent []uint32
	// Holds the branch of vertex `n`. The first son keeps its parent's branch; every later son starts a new one.
	// The root's chain is branch 0
	Branch []uint32
	// How many branches the tree has
	BranchCount uint32
	// The fields below are set by the DFS only: moves don't keep them. Run a fresh DFS when they're needed again.

	// Holds the order in which the DFS reached vertex `n` (the root is 0). Ancestors always have smaller numbers
	Num []uint32
	// Holds the vertices in the order the DFS reached them: Order[Num[v]] == v.
	// Vertices the DFS never reached are missing, so len(Order) < n means the graph is disconnected
	Order []uint32
	// Holds the size of the subtree hanging from vertex `n`, itself included.
	// The subtree is Order[Num[n] : Num[n]+Size[n]]
	Size []uint32
	// Holds the smallest Num that vertex `n`'s subtree reaches: itself, its descendants,
	// or any vertex a back edge from the subtree lands on
	Low1 []uint32
	// Holds the second smallest Num of the same set, distinct from Low1. Equals Num[n] only for a leaf with no back edges
	Low2 []uint32
}

// fillDfs visits `cur` and, recursively, every unvisited vertex reachable from it, filling every field of `dfs`.
// Fails if a reached vertex has `req` edges or fewer.
func fillDfs(g graph.Graph, visited []bool, dfs *DfsTree, cur uint32, req int) error {
	neighbors, _, err := g.UnweightedNeighboors(cur, req)
	if err != nil {
		return err
	}

	visited[cur] = true
	dfs.Num[cur] = uint32(len(dfs.Order))
	dfs.Order = append(dfs.Order, cur)
	dfs.Size[cur] = 1
	dfs.Low1[cur], dfs.Low2[cur] = dfs.Num[cur], dfs.Num[cur]

	for x := range neighbors {
		dfs.Adj[cur] = append(dfs.Adj[cur], x)
		if visited[x] {
			// A visited neighbour with a larger number is a descendant: its side already recorded the edge
			if x != dfs.Parent[cur] && dfs.Num[x] < dfs.Num[cur] {
				dfs.Back[cur] = append(dfs.Back[cur], x)
				keepTwo(&dfs.Low1[cur], &dfs.Low2[cur], dfs.Num[x])
			}
			continue
		}

		dfs.Parent[x] = cur
		dfs.Branch[x] = dfs.Branch[cur]
		if len(dfs.Sons[cur]) > 0 {
			dfs.Branch[x] = dfs.BranchCount
			dfs.BranchCount++
		}
		dfs.Sons[cur] = append(dfs.Sons[cur], x)

		if err := fillDfs(g, visited, dfs, x, req); err != nil {
			return err
		}

		dfs.Size[cur] += dfs.Size[x]
		keepTwo(&dfs.Low1[cur], &dfs.Low2[cur], dfs.Low1[x])
		keepTwo(&dfs.Low1[cur], &dfs.Low2[cur], dfs.Low2[x])
	}

	return nil
}

// keepTwo adds `x` to the set summarized by `l1` and `l2` (its two smallest distinct values, or `l1` == `l2` while it holds one),
// keeping the two smallest distinct values.
// Function created by claude
func keepTwo(l1, l2 *uint32, x uint32) {
	if x < *l1 {
		*l2, *l1 = *l1, x
	} else if x != *l1 && (x < *l2 || *l1 == *l2) {
		*l2 = x
	}
}

// rotate reverses the stretch `top` … `bottom` of one branch, so `bottom` heads it and `top` ends it: a → b → c becomes c → b → a.
// Every other son stays on its vertex. `bottom` keeps its old parent and `top`'s old parent keeps `top` as a son: the caller relinks both.
func (dfs *DfsTree) rotate(bottom uint32, top uint32) {
	cur, up := bottom, dfs.Parent[bottom]
	for cur != top {
		next := dfs.Parent[up]
		dfs.Sons[up] = slices.DeleteFunc(dfs.Sons[up], func(s uint32) bool { return s == cur })
		dfs.Sons[cur] = slices.Insert(dfs.Sons[cur], 0, up)
		dfs.Parent[up] = cur
		cur, up = up, next
	}
}

// TryMove inserts the stretch of one branch between `targetBeg` and `targetEnd` between `beg` and its son `end`,
// giving beg → targetBeg … targetEnd → end. The stretch is reversed when `targetEnd` is above `targetBeg`.
// `beg` must be adjacent to `targetBeg` and `end` to `targetEnd`: the caller picks them (see Adj).
// What hung from the stretch stays on its vertex; what continued its branch below it gets a new branch.
//
// Refuses, leaving the tree untouched, when `end` isn't `beg`'s son, a target is `beg` or `end`,
// the targets aren't one stretch of a branch, or the stretch holds an ancestor of `beg` (moving it would cut `beg` off the root).
//
// Returns `beg` after a move and `end` when it refuses.
func (dfs *DfsTree) TryMove(beg, end, targetBeg, targetEnd uint32) uint32 {
	if end == dfs.Root || dfs.Parent[end] != beg {
		return end
	}
	if targetBeg == beg || targetBeg == end || targetEnd == beg || targetEnd == end {
		return end
	}

	top, bottom, ok := dfs.stretch(targetBeg, targetEnd)
	if !ok || dfs.isAncestor(top, beg) {
		return end
	}

	branch := dfs.Branch[top]
	hasRest := len(dfs.Sons[bottom]) > 0 && dfs.Branch[dfs.Sons[bottom][0]] == branch
	var rest uint32
	if hasRest {
		rest = dfs.Sons[bottom][0]
	}

	p := dfs.Parent[top]
	dfs.Sons[p] = slices.DeleteFunc(dfs.Sons[p], func(s uint32) bool { return s == top })
	if top == targetEnd {
		dfs.rotate(bottom, top)
	}

	dfs.Sons[beg][slices.Index(dfs.Sons[beg], end)] = targetBeg
	dfs.Parent[targetBeg] = beg
	dfs.Sons[targetEnd] = slices.Insert(dfs.Sons[targetEnd], 0, end)
	dfs.Parent[end] = targetEnd

	// The stretch now continues `end`'s branch
	for v := targetEnd; ; v = dfs.Parent[v] {
		dfs.Branch[v] = dfs.Branch[end]
		if v == targetBeg {
			break
		}
	}

	// `rest` is no longer its vertex's first son, so its chain can't keep the id the part above the stretch still uses
	if hasRest {
		id := dfs.BranchCount
		dfs.BranchCount++
		for v := rest; ; v = dfs.Sons[v][0] {
			dfs.Branch[v] = id
			if len(dfs.Sons[v]) == 0 || dfs.Branch[dfs.Sons[v][0]] != branch {
				break
			}
		}
	}

	return beg
}

// Hang moves `x`, and what continues its branch below it, under `tail` as its first son: tail → x → ….
// When `x` ends its branch, the stretch from its branch head down to `x` goes instead, reversed: tail → x → … → head.
// Everything moved joins `tail`'s branch; what hangs from it stays on its vertex. `tail` must be adjacent to `x`: the caller picks it.
//
// Refuses (returns false) when `tail` already has a son in its branch, or `x` is `tail` or one of its ancestors.
func (dfs *DfsTree) Hang(tail, x uint32) bool {
	if _, ok := dfs.branchDown(tail); ok || dfs.isAncestor(x, tail) {
		return false
	}

	top := x
	if _, ok := dfs.branchDown(x); !ok {
		for p, up := dfs.branchUp(top); up; p, up = dfs.branchUp(top) {
			top = p
		}
		if dfs.isAncestor(top, tail) {
			top = x
		}
	}

	p := dfs.Parent[top]
	dfs.Sons[p] = slices.DeleteFunc(dfs.Sons[p], func(s uint32) bool { return s == top })
	if top != x {
		dfs.rotate(x, top)
	}

	dfs.Parent[x] = tail
	dfs.Sons[tail] = slices.Insert(dfs.Sons[tail], 0, x)
	for v := x; ; {
		next, ok := dfs.branchDown(v)
		dfs.Branch[v] = dfs.Branch[tail]
		if !ok {
			break
		}
		v = next
	}

	return true
}

// RotateTail is a Pósa rotation on `b`'s branch: b → s … t, with `t` the branch's tail, becomes b → t … s, and `s` is the new tail.
// `t` must be adjacent to `b`: the caller checks it. Returns the new tail; ok is false when `b` ends its branch.
func (dfs *DfsTree) RotateTail(b uint32) (newTail uint32, ok bool) {
	s, ok := dfs.branchDown(b)
	if !ok {
		return 0, false
	}

	t := s
	for next, down := dfs.branchDown(t); down; next, down = dfs.branchDown(t) {
		t = next
	}

	dfs.rotate(t, s)
	dfs.Sons[b][slices.Index(dfs.Sons[b], s)] = t
	dfs.Parent[t] = b

	return s, true
}

// branchDown returns `v`'s son in `v`'s branch, if it has one (always its first son).
// Function created by claude
func (dfs *DfsTree) branchDown(v uint32) (uint32, bool) {
	if len(dfs.Sons[v]) == 0 || dfs.Branch[dfs.Sons[v][0]] != dfs.Branch[v] {
		return 0, false
	}

	return dfs.Sons[v][0], true
}

// stretch climbs from `x` and `y` at once, inside their branch, until one reaches the other.
// Returns the stretch's top and bottom; ok is false when they aren't on one stretch of a branch.
// Function created by claude
func (dfs *DfsTree) stretch(x, y uint32) (top, bottom uint32, ok bool) {
	if dfs.Branch[x] != dfs.Branch[y] {
		return 0, 0, false
	}

	cx, cy := x, y
	for {
		if cx == y {
			return y, x, true
		}
		if cy == x {
			return x, y, true
		}

		nx, upX := dfs.branchUp(cx)
		ny, upY := dfs.branchUp(cy)
		if !upX && !upY {
			return 0, 0, false
		}
		if upX {
			cx = nx
		}
		if upY {
			cy = ny
		}
	}
}

// branchUp returns `v`'s parent and whether it's in `v`'s branch.
// Function created by claude
func (dfs *DfsTree) branchUp(v uint32) (uint32, bool) {
	p := dfs.Parent[v]
	return p, v != dfs.Root && dfs.Branch[p] == dfs.Branch[v]
}

// isAncestor reports whether `a` is `v` or one of its ancestors, climbing from `v` to the root.
// Function created by claude
func (dfs *DfsTree) isAncestor(a, v uint32) bool {
	for v != a {
		if v == dfs.Root {
			return false
		}
		v = dfs.Parent[v]
	}

	return true
}

// IsForceEdge reports whether vertex `e` has degree 2, so a Hamiltonian cycle must use both of its edges.
func (dfs *DfsTree) IsForceEdge(e uint32) bool {
	return len(dfs.Adj[e]) == 2
}

func (dfs *DfsTree) VertexFamily(v uint32) VertFamily {
	fam := VertFamily{
		Father: o.Empty[uint32](),
		Child:  o.Empty[uint32](),
	}

	if v != dfs.Parent[v] {
		fam.Father = o.Of(dfs.Parent[v])
	}

	if len(dfs.Sons[v]) > 0 && dfs.Branch[dfs.Sons[v][0]] == dfs.Branch[v] {
		fam.Child = o.Of(dfs.Sons[v][0])
	}

	return fam
}

// RunDfs runs a DFS over `g` starting at `root`.
//
// req: minimum required edges per vertex. Stops early with an error if a reached vertex has `req` edges or fewer (-1 disables it).
func RunDfs(g graph.Graph, root uint32, req int) (*DfsTree, error) {
	vertCount := g.Vertices()

	if root >= vertCount {
		return nil, fmt.Errorf("Vertex #%d (the selected root) doesn't exist. Graph only contains %d vertices", root, vertCount)
	}

	dfs := &DfsTree{
		Root:        root,
		Adj:         make([][]uint32, vertCount),
		Sons:        make([][]uint32, vertCount),
		Back:        make([][]uint32, vertCount),
		Parent:      make([]uint32, vertCount),
		Branch:      make([]uint32, vertCount),
		BranchCount: 1,
		Num:         make([]uint32, vertCount),
		Order:       make([]uint32, 0, vertCount),
		Size:        make([]uint32, vertCount),
		Low1:        make([]uint32, vertCount),
		Low2:        make([]uint32, vertCount),
	}
	dfs.Parent[root] = root

	if err := fillDfs(g, make([]bool, vertCount), dfs, root, req); err != nil {
		return nil, err
	}

	return dfs, nil
}
