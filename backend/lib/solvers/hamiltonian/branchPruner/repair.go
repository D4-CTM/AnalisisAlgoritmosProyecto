package branchpruner

import (
	"backend/lib/structures/bfs"
	"context"
	"slices"
)

// The vertices of the piece at `top`, from top to tail, or nil when the piece forks
// Function created by claude
func pieceChain(bt *bfs.BfsTree, top uint32) []uint32 {
	tail := bt.TailOf(top)
	if len(bt.Sons[tail]) != 0 {
		return nil
	}
	return bt.ChainBetween(top, tail)
}

// Joins the pieces at `p` and `q` into one when an end of one touches an end of the other, turning either around if
// needed. The joined piece gets a branch of its own. Reports whether they were joined
// Function created by claude
func joinPieces(bt *bfs.BfsTree, p, q uint32) bool {
	cp, cq := pieceChain(bt, p), pieceChain(bt, q)
	if cp == nil || cq == nil {
		return false
	}

	for range 2 {
		for range 2 {
			if slices.Contains(bt.Cross[cp[len(cp)-1]], cq[0]) {
				chain := append(cp, cq...)
				for _, v := range chain {
					bt.Cut(v)
				}
				for i := 1; i < len(chain); i++ {
					bt.Link(chain[i-1], chain[i])
				}
				bt.SetBranch(chain[0], bt.NewBranch(chain[0]))
				return true
			}
			slices.Reverse(cq)
		}
		slices.Reverse(cp)
	}

	return false
}

// Joins the detached pieces whose ends touch, until no two do. Reports whether any were joined
// Function created by claude
func mergePieces(bt *bfs.BfsTree) bool {
	merged := false

	for joined := true; joined; {
		joined = false
		tops := bt.Detached()

	pairs:
		for i, p := range tops {
			for _, q := range tops[i+1:] {
				if joinPieces(bt, p, q) {
					joined, merged = true, true
					break pairs
				}
			}
		}
	}

	return merged
}

// Extends the line, then joins the pieces left that touch each other and extends again, while that joins something.
// It's at most one round per vertex. `seen` is passed to extendLine
// Function created by claude
func extendMerged(ctx context.Context, b *bfs.BfsTree, root uint32, seen map[string]bool) error {
	for range b.VertCount {
		if err := extendLine(ctx, b, root, seen); err != nil || isCycle(b, root) || !mergePieces(b) {
			return err
		}
	}

	return nil
}

// The son of the root whose half holds `v`, while the way up from `v` is one chain. False for the root, a piece, or
// a fork on the way
// Function created by claude
func halfOf(bt *bfs.BfsTree, v uint32) (uint32, bool) {
	if v == bt.Root {
		return 0, false
	}

	for bt.Parent[v] != bt.Root {
		p := bt.Parent[v]
		if p == v || len(bt.Sons[p]) != 1 {
			return 0, false
		}
		v = p
	}

	return v, true
}

// The two halves of the line through the root swap their tails: with `u` (son of p) in one half adjacent to `q` (father
// of w) in the other, u and what's below it hang from q, and w and what's below it from p. On the line that reverses
// the stretch from p to q, root included. When p isn't adjacent to w, w's tail is left as a piece. Reports whether it
// moved
// Function created by claude
func swapTails(bt *bfs.BfsTree, u, q uint32) bool {
	hu, okU := halfOf(bt, u)
	hq, okQ := halfOf(bt, q)
	if !okU || !okQ || hu == hq || len(bt.Sons[q]) > 1 || !slices.Contains(bt.Cross[u], q) {
		return false
	}

	// Hang, not Link: when p is the root it keeps its other son
	p := bt.Parent[u]
	bt.Cut(u)
	if len(bt.Sons[q]) == 1 {
		w := bt.Sons[q][0]
		bt.Cut(w)
		if slices.Contains(bt.Cross[p], w) {
			bt.Hang(p, w)
			bt.SetBranch(w, bt.VertBranch[p])
		} else {
			bt.SetBranch(w, bt.NewBranch(w))
		}
	}
	bt.Hang(q, u)
	bt.SetBranch(u, bt.VertBranch[q])

	return true
}

// Reports whether the edges that degree-2 vertices force prove there is no Hamiltonian cycle. A vertex with 2 edges
// left uses both, and one with 2 forced edges can't use the rest; it fails when a vertex is left with fewer than 2
// edges, gets more than 2 forced, or the forced edges close a cycle shorter than every vertex. The edges are read from
// the tree, so it works at any point of the pruning
// Function created by claude
func noCycleForced(b *bfs.BfsTree) bool {
	n := b.VertCount
	avail, forced := make([][]bool, n), make([][]bool, n)
	deg, fdeg := make([]uint32, n), make([]uint32, n)
	for v := range n {
		avail[v], forced[v] = make([]bool, n), make([]bool, n)
	}
	for v := range n {
		for _, u := range slices.Concat(b.Sons[v], b.Cross[v]) {
			if !avail[v][u] {
				avail[v][u], avail[u][v] = true, true
				deg[v]++
				deg[u]++
			}
		}
	}

	// Forced paths as a union-find: forcing an edge inside one path closes a cycle over all of its vertices
	comp, size := make([]uint32, n), make([]uint32, n)
	for v := range n {
		comp[v], size[v] = v, 1
	}
	find := func(v uint32) uint32 {
		for comp[v] != v {
			comp[v] = comp[comp[v]]
			v = comp[v]
		}
		return v
	}

	for changed := true; changed; {
		changed = false
		for v := range n {
			if deg[v] < 2 || fdeg[v] > 2 {
				return true
			}

			for u := range n {
				if !avail[v][u] || forced[v][u] {
					continue
				}

				switch {
				case deg[v] == 2:
					forced[v][u], forced[u][v] = true, true
					fdeg[v]++
					fdeg[u]++
					cv, cu := find(v), find(u)
					if cv == cu {
						if size[cv] < n {
							return true
						}
					} else {
						comp[cu] = cv
						size[cv] += size[cu]
					}
				case fdeg[v] == 2:
					avail[v][u], avail[u][v] = false, false
					deg[v]--
					deg[u]--
				default:
					continue
				}
				changed = true
			}
		}
	}

	return false
}

// Runs after `prune` when it leaves no cycle: joins the pieces that touch and extends again. If that doesn't close it
// either and the forced edges don't rule a cycle out, tries every take inside one branch (`flip`) and every swap of
// the halves' tails (`swapTails`) on every line the rotations reach, joining and extending each copy again. Keeps the
// first copy that closes
// Function created by claude
func repair(ctx context.Context, b *bfs.BfsTree, root uint32) error {
	if isCycle(b, root) {
		return nil
	}
	// prune ended with extendLine: only joined pieces give it something new to extend
	if mergePieces(b) {
		if err := extendMerged(ctx, b, root, nil); err != nil || isCycle(b, root) {
			return err
		}
	}
	if noCycleForced(b) {
		return nil
	}

	// searchLine visits every line one rotation apart once: a goal that never holds collects them
	lines := []*bfs.BfsTree{}
	collect := func(c *bfs.BfsTree, _, _ uint32) bool {
		lines = append(lines, c)
		return false
	}
	if _, err := searchLine(ctx, b.Copy(), root, collect, nil); err != nil {
		return err
	}
	if len(lines) == 0 {
		lines = append(lines, b)
	}

	// Shared by every try: a shape one try already searched from isn't searched again
	seen := map[string]bool{}
	moves := []func(bt *bfs.BfsTree, a, c uint32) bool{flip, swapTails}
	for _, l := range lines {
		// A move that fails leaves its copy as it was, so the next one reuses it
		var try *bfs.BfsTree
		for a := range l.VertCount {
			for _, c := range l.Cross[a] {
				for _, move := range moves {
					if err := ctx.Err(); err != nil {
						return err
					}

					if try == nil {
						try = l.Copy()
					}
					if !move(try, a, c) {
						continue
					}
					mergePieces(try)
					if err := extendMerged(ctx, try, root, seen); err != nil {
						return err
					}
					if isCycle(try, root) {
						*b = *try
						return nil
					}
					try = nil
				}
			}
		}
	}

	return nil
}
