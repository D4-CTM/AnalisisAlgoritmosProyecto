package branchpruner

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
)

// Times a pass may take a vertex: every take counts one more for a vertex below it, so a pass makes at most
// MAX_TAKES * n takes. 1 and 2 lose cycles `repair` then can't recover (TestV1EveryRoot)
const MAX_TAKES uint8 = 3

type MoveRange struct {
	Branch, Start, End uint32
}

// Puts the stretch source.Start…source.End between target.Start and its son target.End, or under target.Start when
// both are the same (a leaf). source.Start must be adjacent to target.Start and source.End to target.End, and
// source.Branch is the branch of the stretch's top.
//
// Returns the pieces left detached below the stretch
func splice(bt *bfs.BfsTree, target MoveRange, source MoveRange) ([]uint32, bool) {
	// The stretch can't hold an ancestor of target.Start. If any of it is one, so is its top
	if bt.IsAncestorBranch(source.Branch, target.Start) {
		return nil, false
	}

	// down: the stretch from top to bottom. ins: the order it goes in
	down := bt.ChainBetween(source.Start, source.End)
	ins := down
	if down == nil {
		down = bt.ChainBetween(source.End, source.Start)
		if down == nil {
			return nil, false
		}
		ins = slices.Clone(down)
		slices.Reverse(ins)
	}

	// Cut it out. What hangs below it becomes detached pieces, each its own branch
	hi, lo := down[0], down[len(down)-1]
	bt.Cut(hi)

	left := slices.Clone(bt.Sons[lo])
	for _, s := range left {
		bt.Cut(s)
		bt.SetBranch(s, bt.NewBranch(s))
	}

	// Link it in: target.Start → ins… → target.End
	prev := target.Start
	for _, v := range ins {
		bt.Link(prev, v)
		bt.VertBranch[v] = target.Branch
		prev = v
	}

	if target.End == target.Start {
		bt.Sons[prev] = bt.Sons[prev][:0]
		return left, true
	}

	// The old edge target.Start-target.End becomes a cross edge
	bt.Link(prev, target.End)
	bt.AddCross(target.Start, target.End)

	return left, true
}

// A take inside one branch: a → b → … → c → d, with `a` adjacent to `c`, becomes a → c → … → b. When b is adjacent
// to d, d and what's below it hang from b, so nothing leaves the chain; otherwise they are left as a piece, with a
// branch of its own, to be given back. Reports whether it moved
func flip(bt *bfs.BfsTree, a, c uint32) bool {
	if len(bt.Sons[c]) != 1 {
		return false
	}
	d := bt.Sons[c][0]

	// With d cut off, c is an end: rotating it on `a` reverses b…c, and b ends as the tail
	bt.Cut(d)
	if !bt.PosaRotation(c, a) {
		bt.Link(c, d)
		return false
	}

	if b := bt.TailOf(c); slices.Contains(bt.Cross[b], d) {
		bt.Link(b, d)
	} else {
		// Otherwise it looks like an ancestor of the line it left, and splice refuses to move it
		bt.SetBranch(d, bt.NewBranch(d))
	}

	return true
}

// The first vertex of the chain from `top` that is adjacent to `f`
// Function created by claude
func firstNextTo(bt *bfs.BfsTree, top, f uint32) (uint32, bool) {
	for v := top; ; v = bt.Sons[v][0] {
		if slices.Contains(bt.Cross[v], f) {
			return v, true
		}
		if len(bt.Sons[v]) != 1 {
			return 0, false
		}
	}
}

// Puts into `target` the stretch of the piece at `top` down to its first vertex adjacent to `y`, an end of target:
// that vertex goes next to `y`, and `top` next to the other end
func giveInto(bt *bfs.BfsTree, target MoveRange, top, y uint32) ([]uint32, bool) {
	e, ok := firstNextTo(bt, top, y)
	if !ok {
		return nil, false
	}

	source := MoveRange{Branch: bt.VertBranch[top], Start: top, End: e}
	if y == target.Start {
		source.Start, source.End = e, top
	}

	return splice(bt, target, source)
}

// Enters the piece at `top`: for each tree vertex x it touches, looks for a piece vertex adjacent to x's father or
// son and puts the stretch between them in between
func giveBetween(bt *bfs.BfsTree, top uint32) ([]uint32, bool) {
	for _, x := range bt.Cross[top] {
		if !bt.Attached(x) {
			continue
		}

		branch := bt.VertBranch[x]
		fam, _ := bt.FamilyOf(x)

		if p, ok := fam.Parent.Get(); ok {
			if left, ok := giveInto(bt, MoveRange{branch, p, x}, top, p); ok {
				return left, true
			}
		}
		if s, ok := fam.Son.Get(); ok {
			if left, ok := giveInto(bt, MoveRange{branch, x, s}, top, s); ok {
				return left, true
			}
		}
	}

	return nil, false
}

// Hangs the piece at `top` under a leaf it touches. Its chain joins the leaf's branch
func giveUnder(bt *bfs.BfsTree, top uint32) bool {
	for _, x := range bt.Cross[top] {
		if len(bt.Sons[x]) == 0 && bt.Attached(x) {
			bt.Link(x, top)
			bt.SetBranch(top, bt.VertBranch[x])
			return true
		}
	}

	return false
}

// Gives the detached pieces back to the tree. What's left below a given stretch is given next, and a piece that fits
// nowhere stays detached. Reports whether anything was given
func give(bt *bfs.BfsTree, pieces []uint32) bool {
	moved := false

	for len(pieces) > 0 {
		top := pieces[len(pieces)-1]
		pieces = pieces[:len(pieces)-1]

		left, given := giveBetween(bt, top)
		if !given {
			given = giveUnder(bt, top)
		}

		pieces = append(pieces, left...)
		moved = moved || given
		if statsOn && given {
			stats.Gives++
		}
	}

	return moved
}

// av: Adjacent Vertices from the source vertex in other branches. The last one in a branch is the one used
//
// mr: Target move range. The tree edge (Start and its son End) a stretch from another branch is moved into
//
// famVert: either the son or the parent of the source vertex
//
// taken: how many times each vertex was taken this pass (see takeable)
func takeBetween(b *bfs.BfsTree, av []uint32, mr MoveRange, famVert uint32, taken []uint8) bool {
	famVertSons, _ := b.OtherBranchNeighbours(famVert)

	for famVertSon := range famVertSons {
		famVertSonBranch := b.VertBranch[famVertSon]

		i := len(av) - 1
		for i >= 0 && b.VertBranch[av[i]] != famVertSonBranch {
			i--
		}
		if i < 0 {
			continue
		}
		avSon := av[i]

		// The stretch starts next to mr.Start and ends next to mr.End
		source := MoveRange{Branch: famVertSonBranch, Start: avSon, End: famVertSon}
		if famVert == mr.Start {
			source.Start, source.End = famVertSon, avSon
		}

		stretch := takeable(b, taken, source.Start, source.End)
		if stretch == nil {
			continue
		}

		left, ok := splice(b, mr, source)
		if !ok {
			continue
		}

		markTaken(taken, stretch)
		give(b, left)
		return true
	}

	return false
}

// The vertices of the stretch between `a` and `c`, whichever is above, when one of them was taken fewer than MAX_TAKES
// times this pass. Nil otherwise
// Function created by claude
func takeable(b *bfs.BfsTree, taken []uint8, a, c uint32) []uint32 {
	stretch := b.ChainBetween(a, c)
	if stretch == nil {
		stretch = b.ChainBetween(c, a)
	}

	for _, v := range stretch {
		if taken[v] < MAX_TAKES {
			return stretch
		}
	}

	return nil
}

// Counts one more take this pass for every vertex of `stretch`
// Function created by claude
func markTaken(taken []uint8, stretch []uint32) {
	if statsOn {
		stats.Takes++
	}
	for _, v := range stretch {
		taken[v] = min(taken[v]+1, MAX_TAKES)
	}
}

// The other end of the stretch hangUnder moves from `a`: a's tail when `a` has sons, its branch's head when it's a leaf
// Function created by claude
func hangEnd(b *bfs.BfsTree, a uint32) uint32 {
	if len(b.Sons[a]) > 0 {
		return b.TailOf(a)
	}
	return b.BranchHead[b.VertBranch[a]]
}

// Hangs under the leaf `v` the stretch from its neighbour `a`: down to a's tail when `a` has sons, up to its branch's
// head when it's a leaf. Returns the pieces left detached
func hangUnder(b *bfs.BfsTree, v, a uint32) ([]uint32, bool) {
	return splice(b, MoveRange{b.VertBranch[v], v, v}, MoveRange{b.VertBranch[a], a, hangEnd(b, a)})
}

// v is a leaf: hangs under it a stretch from an adjacent vertex in another branch, skipping stretches takeable refuses
func takeUnder(b *bfs.BfsTree, v uint32, taken []uint8) bool {
	adj, _ := b.OtherBranchNeighbours(v)

	for a := range adj {
		stretch := takeable(b, taken, a, hangEnd(b, a))
		if stretch == nil {
			continue
		}

		if left, ok := hangUnder(b, v, a); ok {
			markTaken(taken, stretch)
			give(b, left)
			return true
		}
	}

	return false
}

// v is a stuck leaf: rotates it on a vertex above it that it's adjacent to, and takes under the new end. Rotates back
// when that doesn't help
// Function created by claude
func rotateUnder(b *bfs.BfsTree, v uint32, taken []uint8) bool {
	if isCycle(b, b.Root) {
		return false
	}

	for _, a := range slices.Clone(b.Cross[v]) {
		if !b.PosaRotation(v, a) {
			continue
		}

		end := b.TailOf(v)
		if takeUnder(b, end, taken) || isCycle(b, b.Root) {
			return true
		}
		b.PosaRotation(end, a)
	}

	return false
}

// Tries to take a stretch from another branch around `v`. Reports whether anything moved
func takeAt(b *bfs.BfsTree, v uint32, cur *uint32, taken []uint8) bool {
	adj, _ := b.OtherBranchNeighbours(v)
	av := slices.Collect(adj)

	if len(av) == 0 {
		return len(b.Sons[v]) == 0 && rotateUnder(b, v, taken)
	}

	branch := b.VertBranch[v]
	fam, _ := b.FamilyOf(v)
	if parent, ok := fam.Parent.Get(); ok {
		if takeBetween(b, av, MoveRange{Branch: branch, Start: parent, End: v}, parent, taken) {
			// Walk again through what was put above v
			*cur = parent
			return true
		}
	}
	if son, ok := fam.Son.Get(); ok {
		return takeBetween(b, av, MoveRange{Branch: branch, Start: v, End: son}, son, taken)
	}
	if len(b.Sons[v]) == 0 {
		return takeUnder(b, v, taken) || rotateUnder(b, v, taken)
	}

	return false
}

// Walks every branch under `root` once. Reports whether anything moved. `taken` counts the takes of each vertex this
// pass
func walkBranches(b *bfs.BfsTree, root uint32, taken []uint8) (bool, error) {
	sons, err := b.SonsOf(root)
	if err != nil {
		return false, err
	}

	moved := false

	// Merges change root's sons: walk a copy and skip the ones moved away
	for _, son := range slices.Clone(sons) {
		if b.Parent[son] != root {
			continue
		}

		cur := son
		br, err := b.ChainFrom(&cur)
		if err != nil {
			return false, err
		}

		for vert := range br {
			moved = takeAt(b, vert, &cur, taken) || moved
		}

		if len(b.Sons[cur]) > 1 {
			sub, err := walkBranches(b, cur, taken)
			if err != nil {
				return false, err
			}
			moved = moved || sub
		}
	}

	return moved, nil
}

// Walks the branches and gives the detached pieces until the tree is a cycle or nothing moves, then extends and closes
// the line with rotations. Branches take from each other, so the walk is capped at one pass per vertex, and a pass takes
// each vertex at most MAX_TAKES times
// Function created by claude
func prune(ctx context.Context, b *bfs.BfsTree, root uint32) error {
	taken := make([]uint8, b.VertCount)
	for pass := range b.VertCount {
		if err := ctx.Err(); err != nil {
			return err
		}

		clear(taken)
		var takes, gives int
		if statsOn {
			takes, gives = stats.Takes, stats.Gives
			stats.Passes++
		}
		moved, err := walkBranches(b, root, taken)
		if err != nil {
			return err
		}

		moved = give(b, b.Detached()) || moved
		if statsOn {
			stats.PassLog = append(stats.PassLog, passRec{stats.Takes - takes, stats.Gives - gives, len(b.Detached()), moved})
		}
		if traceOn {
			trace("prune: pass %d done, moved %v, %d detached", pass+1, moved, len(b.Detached()))
		}
		if !moved || isCycle(b, root) {
			break
		}
	}

	trace("prune: walk finished, extending the line")
	return extendLine(ctx, b, root, nil)
}

// The tree is a Hamiltonian cycle when it's one line through the root covering every vertex, with adjacent ends
// Function created by claude
func isCycle(b *bfs.BfsTree, root uint32) bool {
	e1, e2, count, ok := lineEnds(b, root)
	return ok && count == b.VertCount && count >= 3 && closes(b, e1, e2)
}

// Reports whether the branch & prune finds a Hamiltonian cycle in `g`, starting the BFS tree at `root`: the forced
// edges (see forcedEdges), `prune`, then `repair` when that leaves no cycle.
// `false` means no cycle was found, not that none exists. Fails with ctx.Err() once `ctx` is done.
//
// The version the dispatcher runs by default: it never counts nor traces, whatever the environment says. DebugV1 is
// the same search with both
func FinalV1(ctx context.Context, g graph.Graph, root uint32, errorOnDisjointed bool) (found bool, err error) {
	trace("start: %d vertices, %d edges, root %d", g.Vertices(), g.Edges(), root)
	b, err := bfs.CreateBfsTree(g, root, 1, errorOnDisjointed)
	if err != nil {
		return false, err
	}

	// What the degree-2 vertices force holds for the whole run: the edges no cycle can use leave the tree, and when
	// every edge is forced they are the cycle
	if err := ctx.Err(); err != nil {
		return false, err
	}
	forced, unusable, ok := forcedEdges(b)
	if statsOn {
		stats.Dropped = len(unusable)
		for _, f := range forced {
			if len(f) == 2 {
				stats.Forced++
			}
		}
	}
	if !ok {
		trace("bfs: forced edges rule a cycle out")
		if statsOn {
			stats.Proved = true
			stats.Phase = "done"
		}
		return false, nil
	}
	dropEdges(b, unusable)
	if seq := forcedCycle(forced, root); seq != nil {
		setLine(b, root, seq)
	}
	trace("bfs: tree built, %d edges unusable, pruning", len(unusable))

	if !isCycle(b, root) {
		if err := prune(ctx, b, root); err != nil {
			trace("prune: stopped: %v", err)
			return false, err
		}
		if traceOn {
			_, _, count, ok := lineEnds(b, root)
			trace("prune: finished, cycle %v, line %v with %d vertices, %d detached", isCycle(b, root), ok, count, len(b.Detached()))
		}
		if statsOn {
			recordPrune(b, root)
			stats.Phase = "repair"
		}
		if err := repair(ctx, b, root); err != nil {
			trace("repair: stopped: %v", err)
			return false, err
		}
	}
	trace("done: cycle %v", isCycle(b, root))
	if statsOn {
		stats.Phase = "done"
	}

	return isCycle(b, root), nil
}
