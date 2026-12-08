package branchpruner

import (
	"backend/lib/structures/bfs"
	"context"
	"encoding/binary"
	"hash/maphash"
	"slices"
)

// The ends of the attached tree when it's one line through the root, and how many vertices it holds. With one son the
// root is an end
// Function created by claude
func lineEnds(b *bfs.BfsTree, root uint32) (uint32, uint32, uint32, bool) {
	sons := b.Sons[root]
	if len(sons) == 0 || len(sons) > 2 {
		return 0, 0, 0, false
	}

	var ends [2]uint32
	ends[0] = root
	count := uint32(1)

	for i, cur := range sons {
		count++
		for len(b.Sons[cur]) == 1 {
			cur = b.Sons[cur][0]
			count++
		}

		if len(b.Sons[cur]) != 0 {
			return 0, 0, 0, false
		}
		ends[i+2-len(sons)] = cur
	}

	return ends[0], ends[1], count, true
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
	b.Hang(root, x)

	for _, s := range b.Sons[root] {
		b.SetBranch(s, b.NewBranch(s))
	}
}

// The lines one move away from `b`: a rotation at either end, inside its half or across the root
// Function created by claude
func nextLines(b *bfs.BfsTree, root uint32) []*bfs.BfsTree {
	out := []*bfs.BfsTree{}
	// A move that fails leaves its copy as it was, so the next one reuses it
	var spare *bfs.BfsTree
	try := func(move func(c *bfs.BfsTree) bool) {
		if statsOn {
			stats.RotTries++
		}
		if spare == nil {
			spare = b.Copy()
			if statsOn {
				stats.Copies++
			}
		}
		if move(spare) {
			out = append(out, spare)
			spare = nil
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

// Seeds shapeHash. Random per run, so which shapes could collide changes from run to run.
var shapeSeed = maphash.MakeSeed()

// Hashes the tree's shape, the parent of every vertex, which fixes the line and the pieces. `key` is a scratch buffer,
// returned for the next call. Stores 8 bytes per shape instead of 4n; two shapes collide with a chance of about 2^-64
// Function created by claude
func shapeHash(key []byte, b *bfs.BfsTree) (uint64, []byte) {
	key = key[:0]
	for _, p := range b.Parent {
		key = binary.LittleEndian.AppendUint32(key, p)
	}
	return maphash.Bytes(shapeSeed, key), key
}

// Searches the rotations of the line's ends, breadth first, for one where `goal` holds and keeps it. Each pair of ends
// is tried once, so it's at most n² lines. `seen`, when not nil, holds the shapes (see shapeHash) earlier searches
// already went through: they are skipped, and this search's shapes are added to it
// Function created by claude
func searchLine(ctx context.Context, b *bfs.BfsTree, root uint32, goal func(c *bfs.BfsTree, e1, e2 uint32) bool, seen map[uint64]struct{}) (found bool, err error) {
	var rec searchRec
	if statsOn {
		rec = searchRec{Phase: stats.Phase, Goal: searchGoal, LineLen: lineLen(b, root), Detached: len(b.Detached()), FoundDepth: -1}
		defer func() {
			rec.Found = found
			recordSearch(rec)
		}()
		searchDepth = 0
	}

	e1, e2, _, ok := lineEnds(b, root)
	if !ok {
		return false, nil
	}
	if goal(b, e1, e2) {
		rec.FoundDepth = 0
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
	seenEnds := map[[2]uint32]bool{pair(e1, e2): true}
	// depths[i]: rotations from b to queue[i]
	queue := []*bfs.BfsTree{b}
	depths := []int{0}
	var key []byte
	expanded := 0

	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		cur, depth := queue[0], depths[0]
		queue, depths = queue[1:], depths[1:]
		if statsOn {
			stats.Searched++
			rec.Expanded++
			rec.Depth = max(rec.Depth, depth)
		}
		if expanded++; expanded%(1<<14) == 0 {
			trace("searchLine: %d lines expanded, %d queued, %d pairs of ends seen", expanded, len(queue), len(seenEnds))
		}

		for _, next := range nextLines(cur, root) {
			if statsOn {
				rec.Generated++
			}
			x, y, _, ok := lineEnds(next, root)
			if !ok || seenEnds[pair(x, y)] {
				if statsOn && ok {
					rec.DupEnds++
				}
				continue
			}
			if seen != nil {
				var h uint64
				h, key = shapeHash(key, next)
				if _, ok := seen[h]; ok {
					if statsOn {
						rec.DupShape++
					}
					continue
				}
				markSeen(seen, h)
			}
			if statsOn {
				searchDepth = depth + 1
			}
			if goal(next, x, y) {
				rec.FoundDepth = depth + 1
				*b = *next
				return true, nil
			}

			seenEnds[pair(x, y)] = true
			queue = append(queue, next)
			depths = append(depths, depth+1)
		}
	}

	return false, nil
}

// Most hashes a `seen` set holds before markSeen empties it: about 1.5 GB. Graphs that finish stay far below it
// (FHCP fhcp-v8: at most about 20.6M), so it only changes runs that would otherwise grow until killed
const SEEN_CAP = 1 << 25

// Adds `h` to `seen`, emptying it first when it holds SEEN_CAP hashes. A shape forgotten that way is only searched
// again
// Function created by claude
func markSeen(seen map[uint64]struct{}, h uint64) {
	if len(seen) >= SEEN_CAP {
		clear(seen)
		if statsOn {
			stats.SeenResets++
		}
	}
	seen[h] = struct{}{}
}

// Seeds edgeHash. Random per run, like shapeSeed
var edgeSeed = maphash.Comparable(shapeSeed, uint64(0))

// Hashes the edge u-v, either way round (a splitmix64 finalizer). A line's hash is the XOR of its edges' hashes: a
// path through a fixed set of vertices is fixed by its edges, so it doesn't depend on the direction it's read in, and a
// rotation, which swaps one edge for another, updates it in O(1)
// Function created by claude
func edgeHash(u, v uint32) uint64 {
	x := (uint64(min(u, v))<<32 | uint64(max(u, v))) ^ edgeSeed
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}

// Makes `b`'s tree the line `seq`, which holds the attached vertices; the pieces stay as they are. The root's sons lead to seq's first and last vertices,
// in that order, and each half and the root get a branch of their own
// Function created by claude
func setLine(b *bfs.BfsTree, root uint32, seq []uint32) {
	for _, v := range seq {
		b.Cut(v)
	}

	r := slices.Index(seq, root)
	halves := [2][]uint32{slices.Clone(seq[:r]), seq[r+1:]}
	slices.Reverse(halves[0])
	for _, h := range halves {
		if len(h) == 0 {
			continue
		}
		b.Hang(root, h[0])
		for i := 1; i < len(h); i++ {
			b.Link(h[i-1], h[i])
		}
	}

	b.SetBranch(root, b.NewBranch(root))
	for _, s := range b.Sons[root] {
		b.SetBranch(s, b.NewBranch(s))
	}
}

// searchLine on the line's vertex sequence instead of on tree copies: searches the Pósa rotations of its ends, breadth
// first, for a line where an end touches a piece (`touch`) or else where the ends are adjacent, and makes `b` that
// line. Each pair of ends is tried once, so it's at most n² lines. A rotation at end p_k on the pivot p_i gives
// p_0 … p_i p_k … p_i+1, so its pair of ends and its hash (see edgeHash) are known before the line is built, and a
// repeated one costs nothing. A line is one []uint32, which the garbage collector doesn't scan, and the buffer of a
// line once expanded is reused for the next one built. `seen`, when not nil, holds the lines (keyed with the pieces'
// shape too) earlier searches already went through: they are skipped, and this search's lines are added to it as
// they're queued
// Function created by claude
func rotateLine(ctx context.Context, b *bfs.BfsTree, root uint32, touch bool, seen map[uint64]struct{}) (found bool, err error) {
	var rec searchRec
	if statsOn {
		rec = searchRec{Phase: stats.Phase, Goal: searchGoal, LineLen: lineLen(b, root), Detached: len(b.Detached()), FoundDepth: -1}
		defer func() {
			rec.Found = found
			recordSearch(rec)
		}()
	}

	start := lineOrder(b, root)
	if start == nil {
		return false, nil
	}
	k := len(start) - 1

	// Every edge of the graph: the cross edges and the line's own. A rotation only changes which are on the line
	adj := make([][]uint32, b.VertCount)
	for v := range b.VertCount {
		adj[v] = slices.Clone(b.Cross[v])
	}
	for i := 1; i <= k; i++ {
		adj[start[i-1]] = append(adj[start[i-1]], start[i])
		adj[start[i]] = append(adj[start[i]], start[i-1])
	}
	onLine := make([]bool, b.VertCount)
	for _, v := range start {
		onLine[v] = true
	}
	// The start line's hash, with the pieces' shape: a line found here is only the same as one found before if the
	// pieces are too
	var startHash uint64
	if seen != nil {
		var prefix []byte
		for v := range b.VertCount {
			if !onLine[v] {
				prefix = binary.LittleEndian.AppendUint32(prefix, b.Parent[v])
			}
		}
		startHash = maphash.Bytes(shapeSeed, prefix)
		for i := 1; i <= k; i++ {
			startHash ^= edgeHash(start[i-1], start[i])
		}
	}
	goal := func(x, y uint32) bool {
		if !touch {
			return slices.Contains(adj[x], y)
		}
		for _, e := range [2]uint32{x, y} {
			if slices.ContainsFunc(adj[e], func(a uint32) bool { return !onLine[a] }) {
				return true
			}
		}
		return false
	}

	if goal(start[0], start[k]) {
		rec.FoundDepth = 0
		return true, nil
	}

	// One bit per pair of ends, set once a line with those ends is queued
	n := uint64(b.VertCount)
	seenEnds := make([]uint64, (n*n+63)/64)
	pairBit := func(x, y uint32) (uint64, uint64) {
		i := uint64(min(x, y))*n + uint64(max(x, y))
		return i / 64, 1 << (i % 64)
	}
	pairs := 1
	w, m := pairBit(start[0], start[k])
	seenEnds[w] |= m
	// depths[i]: rotations from start to queue[i]. hashes[i]: its hash, when `seen` is used
	queue := [][]uint32{start}
	depths := []int{0}
	hashes := []uint64{startHash}
	pos := make([]int, b.VertCount)
	// Buffers of lines already expanded, for the next lines built
	var spare [][]uint32
	expanded := 0

	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		cur, depth, curHash := queue[0], depths[0], hashes[0]
		queue[0] = nil
		queue, depths, hashes = queue[1:], depths[1:], hashes[1:]
		if statsOn {
			stats.Searched++
			rec.Expanded++
			rec.Depth = max(rec.Depth, depth)
		}
		if expanded++; expanded%(1<<14) == 0 {
			trace("rotateLine: %d lines expanded, %d queued, %d pairs of ends seen", expanded, len(queue), pairs)
		}

		for i, v := range cur {
			pos[v] = i
		}
		// Rotates end 0 or end k on each of its neighbours that isn't next to it on the line
		for _, end := range [2]int{0, k} {
			for _, a := range adj[cur[end]] {
				if !onLine[a] {
					continue
				}
				// The rotation drops the line edge cut-a and adds end-a
				i := pos[a]
				var x, y, cut uint32
				if end == k {
					if i == k-1 {
						continue
					}
					x, y, cut = cur[0], cur[i+1], cur[i+1]
				} else {
					if i == 1 {
						continue
					}
					x, y, cut = cur[i-1], cur[k], cur[i-1]
				}
				if statsOn {
					rec.Generated++
				}
				w, m := pairBit(x, y)
				if seenEnds[w]&m != 0 {
					if statsOn {
						rec.DupEnds++
					}
					continue
				}

				var h uint64
				if seen != nil {
					h = curHash ^ edgeHash(cut, a) ^ edgeHash(cur[end], a)
					if _, ok := seen[h]; ok {
						if statsOn {
							rec.DupShape++
						}
						continue
					}
					markSeen(seen, h)
				}

				var next []uint32
				if last := len(spare) - 1; last >= 0 {
					next, spare = spare[last], spare[:last]
				} else {
					next = make([]uint32, len(cur))
				}
				rotated(next, cur, end, i)
				if goal(x, y) {
					rec.FoundDepth = depth + 1
					setLine(b, root, next)
					return true, nil
				}

				seenEnds[w] |= m
				pairs++
				queue = append(queue, next)
				depths = append(depths, depth+1)
				hashes = append(hashes, h)
			}
		}

		spare = append(spare, cur)
	}

	return false, nil
}

// Writes into `next` the line `cur` rotated at its end `end` (0 or the last index) on the pivot at index `i`: the
// stretch between the end and the pivot, the pivot left out, is reversed
// Function created by claude
func rotated(next, cur []uint32, end, i int) {
	k := len(cur) - 1
	if end == k {
		copy(next[:i+1], cur[:i+1])
		for j, v := range cur[i+1:] {
			next[k-j] = v
		}
		return
	}

	copy(next[i:], cur[i:])
	for j, v := range cur[:i] {
		next[i-1-j] = v
	}
}

// rotateLine for a line that holds every vertex, until its ends are adjacent
// Function created by claude
func closeLine(ctx context.Context, b *bfs.BfsTree, root uint32, seen map[uint64]struct{}) (bool, error) {
	setGoal("close")
	return rotateLine(ctx, b, root, false, seen)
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
// adds a vertex, so it's at most n searches. `seen` is passed to every rotateLine
func extendLine(ctx context.Context, b *bfs.BfsTree, root uint32, seen map[uint64]struct{}) error {
	cutForks(b, root)
	give(b, b.Detached())

	for !isCycle(b, root) {
		_, _, count, ok := lineEnds(b, root)
		if !ok {
			return nil
		}
		if count == b.VertCount {
			_, err := closeLine(ctx, b, root, seen)
			return err
		}
		setGoal("touch")
		if found, err := rotateLine(ctx, b, root, true, seen); err != nil || !found {
			return err
		}

		e1, e2, _, _ := lineEnds(b, root)
		e, x, _ := pieceNextTo(b, e1, e2)
		if e == root {
			hangUnderRoot(b, root, x)
		} else if _, ok := hangUnder(b, e, x); !ok {
			return nil
		}
		if statsOn {
			stats.Extensions++
			if curMove != nil {
				curMove.Extensions++
			}
		}
		give(b, b.Detached())
	}

	return nil
}
