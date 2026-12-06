package branchpruner

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
)

// `flip`, without needing b adjacent to d: then what hung below `c` is left as a piece, to be given back. Reports
// whether it moved
func looseFlip(bt *bfs.BfsTree, a, c uint32) bool {
	if flip(bt, a, c) {
		return true
	}
	if len(bt.Sons[c]) != 1 {
		return false
	}

	d := bt.Sons[c][0]
	bt.Cut(d)
	if !bt.PosaRotation(c, a) {
		bt.Link(c, d)
		return false
	}

	// A piece of its own, like the ones splice leaves: otherwise it looks like an ancestor of the line it left
	bt.SetBranch(d, bt.NewBranch(d))
	return true
}

// The vertices of the piece at `top`, from top to tail, or nil when the piece forks
func pieceChain(bt *bfs.BfsTree, top uint32) []uint32 {
	tail := bt.TailOf(top)
	if len(bt.Sons[tail]) != 0 {
		return nil
	}
	return bt.ChainBetween(top, tail)
}

// Joins the pieces at `p` and `q` into one when an end of one touches an end of the other, turning either around if
// needed. The joined piece gets a branch of its own. Reports whether they were joined
func joinPieces(bt *bfs.BfsTree, p, q uint32) bool {
	cp, cq := pieceChain(bt, p), pieceChain(bt, q)
	if cp == nil || cq == nil {
		return false
	}

	for range 2 {
		for range 2 {
			if slices.Contains(bt.Cross[cp[len(cp)-1]], cq[0]) {
				chain := append(slices.Clone(cp), cq...)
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

// Joins the pieces that touch each other and extends the line again, while that joins something. Extending can leave
// new pieces that touch, so it's at most one round per vertex
func extendMerged(ctx context.Context, b *bfs.BfsTree, root uint32) error {
	for range b.VertCount {
		if !mergePieces(b) {
			return extendLine(ctx, b, root)
		}
		if err := extendLine(ctx, b, root); err != nil || isCycle(b, root) {
			return err
		}
	}

	return nil
}

// Prunes like `prune`. When that leaves no cycle, joins the pieces that touch and extends again, and then tries every
// take inside one branch (`looseFlip`) on every line the rotations reach, extending each flipped copy again. Keeps
// the first copy that closes
func devPrune(ctx context.Context, b *bfs.BfsTree, root uint32) error {
	if err := prune(ctx, b, root); err != nil || isCycle(b, root) {
		return err
	}
	if err := extendMerged(ctx, b, root); err != nil || isCycle(b, root) {
		return err
	}

	// searchLine visits every line one rotation apart once: a goal that never holds collects them
	lines := []*bfs.BfsTree{}
	collect := func(c *bfs.BfsTree, _, _ uint32) bool {
		lines = append(lines, c)
		return false
	}
	if _, err := searchLine(ctx, b.Copy(), root, collect); err != nil {
		return err
	}
	if len(lines) == 0 {
		lines = append(lines, b)
	}

	for _, l := range lines {
		for a := range l.VertCount {
			for _, c := range l.Cross[a] {
				if err := ctx.Err(); err != nil {
					return err
				}

				try := l.Copy()
				if !looseFlip(try, a, c) {
					continue
				}
				if err := extendMerged(ctx, try, root); err != nil {
					return err
				}
				if isCycle(try, root) {
					*b = *try
					return nil
				}
			}
		}
	}

	return nil
}

// Development version of V1: the same branch & prune, plus joining touching pieces and takes inside one branch when
// the rotations get stuck.
// `false` means no cycle was found, not that none exists. Fails with ctx.Err() once `ctx` is done.
func DevV1(ctx context.Context, g graph.Graph, root uint32, errorOnDisjointed bool) (bool, error) {
	b, err := bfs.CreateBfsTree(g, root, 1, errorOnDisjointed)
	if err != nil {
		return false, err
	}

	if err := devPrune(ctx, b, root); err != nil {
		return false, err
	}

	return isCycle(b, root), nil
}
