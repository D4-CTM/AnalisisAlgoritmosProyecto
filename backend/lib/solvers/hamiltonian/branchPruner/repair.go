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

// Joins the pieces whose chains (see pieceChain) are `cp` and `cq` into one when an end of one touches an end of the
// other, turning either around if needed. The joined piece gets a branch of its own. Reports whether they were joined;
// when they weren't, `cp` and `cq` are left as they were
// Function created by claude
func joinPieces(bt *bfs.BfsTree, cp, cq []uint32) bool {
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
				if statsOn {
					stats.Joins++
					if curMove != nil {
						curMove.Joins++
					}
				}
				return true
			}
			slices.Reverse(cq)
		}
		slices.Reverse(cp)
	}

	return false
}

// Joins the detached pieces whose ends touch, until no two do. Reports whether any were joined. Each round reads every
// piece's chain once, and a join ends the round
// Function created by claude
func mergePieces(bt *bfs.BfsTree) bool {
	merged := false

	for joined := true; joined; {
		joined = false
		tops := bt.Detached()
		chains := make([][]uint32, len(tops))
		for i, top := range tops {
			chains[i] = pieceChain(bt, top)
		}

	pairs:
		for i, cp := range chains {
			for _, cq := range chains[i+1:] {
				if joinPieces(bt, cp, cq) {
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
func extendMerged(ctx context.Context, b *bfs.BfsTree, root uint32, seen map[uint64]struct{}) error {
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

// Runs after `prune` when it leaves no cycle: joins the pieces that touch and extends again. If that doesn't close it
// either and the forced edges don't rule a cycle out, tries every take inside one branch (`flip`) and every swap of
// the halves' tails (`swapTails`) on every line the rotations reach, as the search reaches it, joining and extending
// each copy again. Keeps the first copy that closes
// Function created by claude
func repair(ctx context.Context, b *bfs.BfsTree, root uint32) error {
	if isCycle(b, root) {
		return nil
	}
	// prune ended with extendLine: only joined pieces give it something new to extend
	if mergePieces(b) {
		if statsOn {
			stats.Merged = true
		}
		trace("repair: merged pieces, extending again")
		if err := extendMerged(ctx, b, root, nil); err != nil || isCycle(b, root) {
			return err
		}
	}
	if noCycleForced(b) {
		if statsOn {
			stats.Proved = true
		}
		trace("repair: forced edges rule a cycle out")
		return nil
	}

	trace("repair: collecting the lines the rotations reach")
	// Shared by every try: a shape one try already searched from isn't searched again
	seen := map[uint64]struct{}{}
	moves := []func(bt *bfs.BfsTree, a, c uint32) bool{flip, swapTails}
	moveNames := []string{"flip", "swap"}
	lines, tries, moved := 0, 0, 0
	var closed *bfs.BfsTree
	var tryErr error

	// Tries every move on line `l`, on a copy. Keeps in `closed` the first copy that closes
	tryLine := func(l *bfs.BfsTree) {
		lineDepth := searchDepth
		lines++
		if statsOn {
			stats.Lines++
			for _, cross := range l.Cross {
				stats.TriesPlanned += len(cross) * len(moves)
			}
		}
		if lines%256 == 1 {
			trace("repair: line %d, %d tries and %d moved so far, %d shapes seen", lines, tries, moved, len(seen))
		}

		// A move that fails leaves its copy as it was, so the next one reuses it
		var try *bfs.BfsTree
		for a := range l.VertCount {
			for _, c := range l.Cross[a] {
				for mi, move := range moves {
					if tryErr = ctx.Err(); tryErr != nil {
						return
					}

					if try == nil {
						try = l.Copy()
						if statsOn {
							stats.Copies++
						}
					}
					if statsOn {
						stats.Tries++
						stats.MoveTries[moveNames[mi]]++
					}
					tries++
					if !move(try, a, c) {
						continue
					}
					moved++
					if moved%1024 == 0 {
						trace("repair: line %d, %d tries and %d moved so far, %d shapes seen", lines, tries, moved, len(seen))
					}

					var rec moveRec
					if statsOn {
						stats.MoveDone[moveNames[mi]]++
						rec = moveRec{Line: lines, LineDepth: lineDepth, Kind: moveNames[mi], A: a, C: c, CloseDepth: -1}
						curMove = &rec
					}
					mergePieces(try)
					if statsOn {
						rec.Detached = len(try.Detached())
					}
					tryErr = extendMerged(ctx, try, root, seen)
					if statsOn {
						stats.Moved++
						stats.Seen = len(seen)
						curMove = nil
						rec.LineAfter, rec.DetachedEnd, rec.Closed = lineLen(try, root), len(try.Detached()), isCycle(try, root)
						stats.MoveLog = append(stats.MoveLog, rec)
					}
					if tryErr != nil {
						return
					}
					if isCycle(try, root) {
						closed = try
						return
					}
					try = nil
				}
			}
		}
	}

	// searchLine visits every line one rotation apart once: a goal that tries the moves on each line it's handed, and
	// holds only once one closes, goes through them without keeping them all
	trace("repair: trying moves on every line the rotations reach")
	setGoal("each")
	tryEach := func(l *bfs.BfsTree, _, _ uint32) bool {
		tryLine(l)
		return closed != nil || tryErr != nil
	}
	if statsOn {
		stats.Copies++
	}
	if _, err := searchLine(ctx, b.Copy(), root, tryEach, nil); err != nil {
		return err
	}
	if lines == 0 {
		if statsOn {
			searchDepth = 0
		}
		tryLine(b)
	}
	if tryErr != nil {
		return tryErr
	}
	if closed != nil {
		*b = *closed
		return nil
	}

	trace("repair: every move tried on %d lines, none closes", lines)
	return nil
}
