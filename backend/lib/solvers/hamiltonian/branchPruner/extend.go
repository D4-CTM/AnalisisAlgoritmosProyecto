package branchpruner

import (
	"backend/lib/structures/bfs"
	"context"
	"slices"
)

// The ends of the attached tree when it's one line through the root, and how many vertices it holds. With one son the
// root is an end
// Function created by claude
func lineEnds(b *bfs.BfsTree, root uint32) (uint32, uint32, uint32, bool) {
	ends := []uint32{}
	count := uint32(1)

	for _, son := range b.Sons[root] {
		cur := son
		br, _ := b.ChainFrom(&cur)
		for range br {
			count++
		}

		if len(b.Sons[cur]) != 0 {
			return 0, 0, 0, false
		}
		ends = append(ends, cur)
	}

	switch len(ends) {
	case 1:
		return root, ends[0], count, true
	case 2:
		return ends[0], ends[1], count, true
	}

	return 0, 0, 0, false
}

// The root has one son and is adjacent to `x` further down: x hangs from the root as its second son. A Pósa rotation
// at the root's end
func splitAt(b *bfs.BfsTree, root, x uint32) bool {
	if len(b.Sons[root]) != 1 || b.Sons[root][0] == x || !b.Attached(x) {
		return false
	}

	hangUnderRoot(b, root, x)
	return true
}

// The root has one son and touches `x`: x and what hangs below it become the root's second son. If x was in a piece,
// what was above it stays a piece
// Function created by claude
func hangUnderRoot(b *bfs.BfsTree, root, x uint32) {
	b.Cut(x)
	b.DelCross(root, x)
	b.Sons[root] = append(b.Sons[root], x)
	b.Parent[x] = root

	for _, s := range b.Sons[root] {
		b.SetBranch(s, b.NewBranch(s))
	}
}

// The lines one move away from `b`: a rotation at either end, inside its half or across the root
// Function created by claude
func nextLines(b *bfs.BfsTree, root uint32) []*bfs.BfsTree {
	out := []*bfs.BfsTree{}
	try := func(move func(c *bfs.BfsTree) bool) {
		if c := b.Copy(); move(c) {
			out = append(out, c)
		}
	}

	e1, e2, _, _ := lineEnds(b, root)
	for _, e := range []uint32{e1, e2} {
		for _, a := range b.Cross[e] {
			if e == root {
				try(func(c *bfs.BfsTree) bool { return splitAt(c, root, a) })
				continue
			}
			if !b.Attached(a) {
				continue
			}

			try(func(c *bfs.BfsTree) bool { return c.PosaRotation(e, a) })
			try(func(c *bfs.BfsTree) bool {
				_, ok := hangUnder(c, e, a)
				return ok
			})
		}
	}

	return out
}

// Searches the rotations of the line's ends, breadth first, for one where `goal` holds and keeps it. Each pair of ends
// is tried once, so it's at most n² lines
// Function created by claude
func searchLine(ctx context.Context, b *bfs.BfsTree, root uint32, goal func(c *bfs.BfsTree, e1, e2 uint32) bool) (bool, error) {
	e1, e2, _, ok := lineEnds(b, root)
	if !ok {
		return false, nil
	}
	if goal(b, e1, e2) {
		return true, nil
	}

	// One label per half, so rotations can run the whole half
	b.SetBranch(root, b.NewBranch(root))
	if len(b.Sons[root]) == 2 {
		for _, s := range b.Sons[root] {
			b.SetBranch(s, b.NewBranch(s))
		}
	}

	pair := func(x, y uint32) [2]uint32 { return [2]uint32{min(x, y), max(x, y)} }
	seen := map[[2]uint32]bool{pair(e1, e2): true}
	queue := []*bfs.BfsTree{b}

	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		cur := queue[0]
		queue = queue[1:]

		for _, next := range nextLines(cur, root) {
			x, y, _, ok := lineEnds(next, root)
			if !ok || seen[pair(x, y)] {
				continue
			}
			if goal(next, x, y) {
				*b = *next
				return true, nil
			}

			seen[pair(x, y)] = true
			queue = append(queue, next)
		}
	}

	return false, nil
}

// The ends are adjacent
// Function created by claude
func closes(b *bfs.BfsTree, e1, e2 uint32) bool {
	return slices.Contains(b.Cross[e1], e2)
}

// A detached vertex next to an end
// Function created by claude
func pieceNextTo(b *bfs.BfsTree, e1, e2 uint32) (uint32, uint32, bool) {
	for _, e := range []uint32{e1, e2} {
		for _, x := range b.Cross[e] {
			if !b.Attached(x) {
				return e, x, true
			}
		}
	}
	return 0, 0, false
}

// Cuts every son of every fork, pieces included, so the tree and every piece are plain lines. The root keeps two sons
func cutForks(b *bfs.BfsTree, root uint32) {
	for v := range b.VertCount {
		if v == root {
			for len(b.Sons[v]) > 2 {
				b.Cut(b.Sons[v][2])
			}
			continue
		}

		if len(b.Sons[v]) > 1 {
			for len(b.Sons[v]) > 0 {
				b.Cut(b.Sons[v][0])
			}
		}
	}
}

// Pósa's rotation–extension: cuts the forks into pieces, then rotates the line's ends until one touches a piece, hangs
// the piece there (under the root too, when it's an end), and gives the rest. Once every vertex is on the line, rotates until its ends close. Every extension
// adds a vertex, so it's at most n searches
func extendLine(ctx context.Context, b *bfs.BfsTree, root uint32) error {
	touches := func(c *bfs.BfsTree, e1, e2 uint32) bool {
		_, _, ok := pieceNextTo(c, e1, e2)
		return ok
	}

	cutForks(b, root)
	give(b, b.Detached())

	for !isCycle(b, root) {
		_, _, count, ok := lineEnds(b, root)
		if !ok {
			return nil
		}
		if count == b.VertCount {
			_, err := searchLine(ctx, b, root, closes)
			return err
		}
		if found, err := searchLine(ctx, b, root, touches); err != nil || !found {
			return err
		}

		e1, e2, _, _ := lineEnds(b, root)
		e, x, _ := pieceNextTo(b, e1, e2)
		if e == root {
			hangUnderRoot(b, root, x)
		} else if _, ok := hangUnder(b, e, x); !ok {
			return nil
		}
		give(b, b.Detached())
	}

	return nil
}
