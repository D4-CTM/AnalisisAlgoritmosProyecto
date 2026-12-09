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
// With `free` nil, sons are taken in neighbour order. Otherwise free[v] counts v's unvisited neighbours, and the next son
// is always the unvisited neighbour with the fewest (Warnsdorff's rule), so the first branch runs into dead ends last.
// Fails if a reached vertex has `req` edges or fewer.
func fillDfs(g graph.Graph, visited []bool, dfs *DfsTree, cur uint32, req int, free []uint32) error {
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
		// Nothing below `cur` is visited yet, so a visited neighbour is an ancestor
		if visited[x] && x != dfs.Parent[cur] {
			dfs.Back[cur] = append(dfs.Back[cur], x)
			keepTwo(&dfs.Low1[cur], &dfs.Low2[cur], dfs.Num[x])
		}
		if free != nil {
			free[x]--
		}
	}

	for next := 0; ; {
		x, ok := uint32(0), false
		if free == nil {
			for ; next < len(dfs.Adj[cur]) && !ok; next++ {
				x, ok = dfs.Adj[cur][next], !visited[dfs.Adj[cur][next]]
			}
		} else {
			x, ok = fewestFree(dfs.Adj[cur], visited, free)
		}
		if !ok {
			break
		}

		dfs.Parent[x] = cur
		dfs.Branch[x] = dfs.Branch[cur]
		if len(dfs.Sons[cur]) > 0 {
			dfs.Branch[x] = dfs.BranchCount
			dfs.BranchCount++
		}
		dfs.Sons[cur] = append(dfs.Sons[cur], x)

		if err := fillDfs(g, visited, dfs, x, req, free); err != nil {
			return err
		}

		dfs.Size[cur] += dfs.Size[x]
		keepTwo(&dfs.Low1[cur], &dfs.Low2[cur], dfs.Low1[x])
		keepTwo(&dfs.Low1[cur], &dfs.Low2[cur], dfs.Low2[x])
	}

	return nil
}

// fewestFree returns the unvisited vertex of `ns` with the fewest unvisited neighbours (free), the first one on a tie,
// and whether there is one.
// Function created by claude
func fewestFree(ns []uint32, visited []bool, free []uint32) (uint32, bool) {
	best, ok := uint32(0), false
	for _, x := range ns {
		if !visited[x] && (!ok || free[x] < free[best]) {
			best, ok = x, true
		}
	}

	return best, ok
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

// The position Line gives a vertex that isn't on the line
const OFF_LINE = ^uint32(0)

// Line returns the line (the root's branch) from the root down, and each vertex's position on it: line[pos[v]] == v,
// or pos[v] == OFF_LINE for a vertex off the line. Reads only what moves keep, so it holds after any move.
// Function created by claude
func (dfs *DfsTree) Line() (line []uint32, pos []uint32) {
	pos = make([]uint32, len(dfs.Adj))
	for i := range pos {
		pos[i] = OFF_LINE
	}

	for v, ok := dfs.Root, true; ok; v, ok = dfs.VertexFamily(v).Child.Get() {
		pos[v] = uint32(len(line))
		line = append(line, v)
	}

	return line, pos
}

// Splice puts `path` on the line: path[0] is a line vertex, the path holds the whole line stretch from it to its last
// line vertex, plus vertices off the line, and the line becomes line[… path[0]] + path + what followed that stretch.
// The path must end on the stretch's last line vertex, unless the stretch reaches the line's tail: then it may end anywhere.
// Only the parents of path vertices change, so what hangs from them moves with them. What continued a moved vertex's old
// branch below it gets a new branch.
//
// Refuses (returns false), leaving the tree untouched, when the path breaks any of that, repeats a vertex, or steps
// between two vertices that aren't neighbours.
// Function created by claude
func (dfs *DfsTree) Splice(path []uint32) bool {
	line, pos := dfs.Line()
	if len(path) < 2 || pos[path[0]] == OFF_LINE {
		return false
	}

	inPath := make(map[uint32]bool, len(path))
	first, last, onLine := pos[path[0]], pos[path[0]], uint32(0)
	for k, v := range path {
		if inPath[v] || (k > 0 && !slices.Contains(dfs.Adj[path[k-1]], v)) {
			return false
		}
		inPath[v] = true

		if pos[v] != OFF_LINE {
			if pos[v] < first {
				return false
			}
			last = max(last, pos[v])
			onLine++
		}
	}
	reachesTail := last == uint32(len(line))-1
	if onLine != last-first+1 || (!reachesTail && path[len(path)-1] != line[last]) {
		return false
	}

	oldBranch := make(map[uint32]uint32, len(path))
	for _, v := range path[1:] {
		oldBranch[v] = dfs.Branch[v]
		p := dfs.Parent[v]
		dfs.Sons[p] = slices.DeleteFunc(dfs.Sons[p], func(s uint32) bool { return s == v })
	}
	for k, v := range path[1:] {
		dfs.Parent[v] = path[k]
		dfs.Sons[path[k]] = slices.Insert(dfs.Sons[path[k]], 0, v)
		dfs.Branch[v] = dfs.Branch[dfs.Root]
	}

	// A vertex taken from the middle of another branch leaves what continued that branch below it as a later son:
	// that chain gets its own id, as in TryMove
	for _, v := range path[1:] {
		for _, s := range dfs.Sons[v] {
			if inPath[s] || dfs.Branch[s] != oldBranch[v] || oldBranch[v] == dfs.Branch[dfs.Root] {
				continue
			}
			id := dfs.BranchCount
			dfs.BranchCount++
			for c := s; ; {
				next, ok := dfs.branchDown(c)
				dfs.Branch[c] = id
				if !ok {
					break
				}
				c = next
			}
		}
	}

	return true
}

// CutVertex returns a vertex whose removal disconnects the graph, and whether there is one.
// The root is one when it has two or more sons; any other vertex `b` is one when a son's subtree reaches nothing above it
// (Low1[son] ≥ Num[b]). Reads the DFS snapshot, so it holds only before any move.
// Function created by claude
func (dfs *DfsTree) CutVertex() (uint32, bool) {
	if len(dfs.Sons[dfs.Root]) > 1 {
		return dfs.Root, true
	}

	for _, b := range dfs.Order {
		if b == dfs.Root {
			continue
		}
		for _, r := range dfs.Sons[b] {
			if dfs.Low1[r] >= dfs.Num[b] {
				return b, true
			}
		}
	}

	return 0, false
}

// CutPair returns two vertices whose removal cuts a son's subtree off the rest of the graph, and whether there are such.
// For a son `r` of `b`, the subtree of `r` only reaches above `b` at one vertex `a` when Low1[r] < Num[b] ≤ Low2[r]:
// then {a, b} cuts it off. Only pairs that leave at least 2 vertices on each side count, so a piece built from either
// side is smaller than the graph. Reads the DFS snapshot, so it holds only before any move.
// Function created by claude
func (dfs *DfsTree) CutPair() (a, b uint32, ok bool) {
	n := uint32(len(dfs.Order))

	for _, b := range dfs.Order {
		for _, r := range dfs.Sons[b] {
			if b == dfs.Root || dfs.Low1[r] >= dfs.Num[b] || dfs.Low2[r] < dfs.Num[b] {
				continue
			}
			if dfs.Size[r] >= 2 && n-dfs.Size[r]-2 >= 2 {
				return dfs.Order[dfs.Low1[r]], b, true
			}
		}
	}

	return 0, 0, false
}

// IsForceEdge reports whether vertex `e` has degree 2, so a Hamiltonian cycle must use both of its edges.
func (dfs *DfsTree) IsForceEdge(e uint32) bool {
	return len(dfs.Adj[e]) == 2
}

// VertexFamily returns the parent of `v` (empty for the root) and the son that continues its branch (empty when `v` ends it).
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
	return runDfs(g, root, req, false)
}

// RunWarnsdorff runs a DFS over `g` from `root` like RunDfs, but always goes on to the unvisited neighbour with the
// fewest unvisited neighbours (Warnsdorff's rule), so the root's branch, the line, comes out long.
//
// req: minimum required edges per vertex. Stops early with an error if a reached vertex has `req` edges or fewer (-1 disables it).
// Function created by claude
func RunWarnsdorff(g graph.Graph, root uint32, req int) (*DfsTree, error) {
	return runDfs(g, root, req, true)
}

// runDfs builds the DFS tree of RunDfs, or of RunWarnsdorff when `warnsdorff` is set.
func runDfs(g graph.Graph, root uint32, req int, warnsdorff bool) (*DfsTree, error) {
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

	var free []uint32
	if warnsdorff {
		free = make([]uint32, vertCount)
		for v := range vertCount {
			_, deg, err := g.UnweightedNeighboors(v, -1)
			if err != nil {
				return nil, err
			}
			free[v] = deg
		}
	}

	if err := fillDfs(g, make([]bool, vertCount), dfs, root, req, free); err != nil {
		return nil, err
	}

	return dfs, nil
}
