package branchpruner

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
)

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
	}

	return moved
}

// av: Adjacent Vertices from the source vertex in other branches. The last one in a branch is the one used
//
// mr: Target move range. The tree edge (Start and its son End) a stretch from another branch is moved into
//
// famVert: either the son or the parent of the source vertex
func takeBetween(b *bfs.BfsTree, av []uint32, mr MoveRange, famVert uint32) bool {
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

		left, ok := splice(b, mr, source)
		if !ok {
			continue
		}

		give(b, left)
		return true
	}

	return false
}

// Hangs under the leaf `v` the stretch from its neighbour `a`: down to a's tail when `a` has sons, up to its branch's
// head when it's a leaf. Returns the pieces left detached
func hangUnder(b *bfs.BfsTree, v, a uint32) ([]uint32, bool) {
	end := b.BranchHead[b.VertBranch[a]]
	if len(b.Sons[a]) > 0 {
		end = b.TailOf(a)
	}

	return splice(b, MoveRange{b.VertBranch[v], v, v}, MoveRange{b.VertBranch[a], a, end})
}

// v is a leaf: hangs under it a stretch from an adjacent vertex in another branch
func takeUnder(b *bfs.BfsTree, v uint32) bool {
	adj, _ := b.OtherBranchNeighbours(v)

	for a := range adj {
		if left, ok := hangUnder(b, v, a); ok {
			give(b, left)
			return true
		}
	}

	return false
}

// v is a stuck leaf: rotates it on a vertex above it that it's adjacent to, and takes under the new end. Rotates back
// when that doesn't help
// Function created by claude
func rotateUnder(b *bfs.BfsTree, v uint32) bool {
	if isCycle(b, b.Root) {
		return false
	}

	for _, a := range slices.Clone(b.Cross[v]) {
		if !b.PosaRotation(v, a) {
			continue
		}

		end := b.TailOf(v)
		if takeUnder(b, end) || isCycle(b, b.Root) {
			return true
		}
		b.PosaRotation(end, a)
	}

	return false
}

// Tries to take a stretch from another branch around `v`. Reports whether anything moved
func takeAt(b *bfs.BfsTree, v uint32, cur *uint32) bool {
	adj, _ := b.OtherBranchNeighbours(v)
	av := slices.Collect(adj)

	if len(av) == 0 {
		return len(b.Sons[v]) == 0 && rotateUnder(b, v)
	}

	branch := b.VertBranch[v]
	fam, _ := b.FamilyOf(v)
	if parent, ok := fam.Parent.Get(); ok {
		if takeBetween(b, av, MoveRange{Branch: branch, Start: parent, End: v}, parent) {
			// Walk again through what was put above v
			*cur = parent
			return true
		}
	}
	if son, ok := fam.Son.Get(); ok {
		return takeBetween(b, av, MoveRange{Branch: branch, Start: v, End: son}, son)
	}
	if len(b.Sons[v]) == 0 {
		return takeUnder(b, v) || rotateUnder(b, v)
	}

	return false
}

// Walks every branch under `root` once. Reports whether anything moved
func walkBranches(b *bfs.BfsTree, root uint32) (bool, error) {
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
			moved = takeAt(b, vert, &cur) || moved
		}

		if len(b.Sons[cur]) > 1 {
			sub, err := walkBranches(b, cur)
			if err != nil {
				return false, err
			}
			moved = moved || sub
		}
	}

	return moved, nil
}

// Walks the branches and gives the detached pieces until the tree is a cycle or nothing moves, then extends and closes
// the line with rotations. Branches take from each other, so the walk is capped at one pass per vertex
// Function created by claude
func prune(ctx context.Context, b *bfs.BfsTree, root uint32) error {
	for range b.VertCount {
		if err := ctx.Err(); err != nil {
			return err
		}

		moved, err := walkBranches(b, root)
		if err != nil {
			return err
		}

		moved = give(b, b.Detached()) || moved
		if !moved || isCycle(b, root) {
			break
		}
	}

	return extendLine(ctx, b, root, nil)
}

// The tree is a Hamiltonian cycle when it's one line through the root covering every vertex, with adjacent ends
// Function created by claude
func isCycle(b *bfs.BfsTree, root uint32) bool {
	e1, e2, count, ok := lineEnds(b, root)
	return ok && count == b.VertCount && count >= 3 && closes(b, e1, e2)
}

// Reports whether the branch & prune finds a Hamiltonian cycle in `g`, starting the BFS tree at `root`: `prune`, then
// `repair` when that leaves no cycle.
// `false` means no cycle was found, not that none exists. Fails with ctx.Err() once `ctx` is done.
func V1(ctx context.Context, g graph.Graph, root uint32, errorOnDisjointed bool) (bool, error) {
	b, err := bfs.CreateBfsTree(g, root, 1, errorOnDisjointed)
	if err != nil {
		return false, err
	}

	if err := prune(ctx, b, root); err != nil {
		return false, err
	}
	if err := repair(ctx, b, root); err != nil {
		return false, err
	}

	return isCycle(b, root), nil
}
