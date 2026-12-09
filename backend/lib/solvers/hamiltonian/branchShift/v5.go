package branchshift

import (
	"backend/lib/structures/dfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
)

// The most tails tailRotations reaches from one line, so closeByRotations builds at most MAX_ROTATION_TAILS² lines
const MAX_ROTATION_TAILS = 64

// cover is a set of vertex-disjoint paths, the lines, through every vertex of a piece. Unlike the DFS tree, a line has
// no parent: both of its ends are free.
type cover struct {
	adj   [][]uint32
	lines [][]uint32        // nil once merged into another line
	owner []int             // the line holding each vertex
	pos   []int             // each vertex's place on its line
	seen  []map[uint32]bool // per line: the ends it has had since it last changed, so rotations don't repeat
}

// newCover turns every branch of `d` into a line, from its head down.
// Function created by claude
func newCover(d *dfs.DfsTree) *cover {
	n := len(d.Adj)
	c := &cover{adj: d.Adj, owner: make([]int, n), pos: make([]int, n)}

	for v := range uint32(n) {
		if v != d.Root && d.Branch[d.Parent[v]] == d.Branch[v] {
			continue
		}
		line := []uint32{}
		for u, ok := v, true; ok; u, ok = d.VertexFamily(u).Child.Get() {
			line = append(line, u)
		}
		c.lines = append(c.lines, nil)
		c.seen = append(c.seen, nil)
		c.set(len(c.lines)-1, line, true)
	}

	return c
}

// set makes `line` the line `i`, and forgets the ends it had when `changed`.
// Function created by claude
func (c *cover) set(i int, line []uint32, changed bool) {
	c.lines[i] = line
	for k, v := range line {
		c.owner[v], c.pos[v] = i, k
	}
	if changed || c.seen[i] == nil {
		c.seen[i] = map[uint32]bool{}
	}
	c.seen[i][line[0]], c.seen[i][line[len(line)-1]] = true, true
}

// add makes `line` a new line.
// Function created by claude
func (c *cover) add(line []uint32) {
	c.lines = append(c.lines, nil)
	c.seen = append(c.seen, nil)
	c.set(len(c.lines)-1, line, true)
}

// count returns how many lines there are.
// Function created by claude
func (c *cover) count() int {
	alive := 0
	for _, line := range c.lines {
		if line != nil {
			alive++
		}
	}
	return alive
}

// longest returns the index of the longest line, the main one.
// Function created by claude
func (c *cover) longest() int {
	best := -1
	for i, line := range c.lines {
		if line != nil && (best < 0 || len(line) > len(c.lines[best])) {
			best = i
		}
	}
	return best
}

// edge reports whether `u` and `v` are neighbours.
func (c *cover) edge(u, v uint32) bool {
	return slices.Contains(c.adj[u], v)
}

// forced reports whether the edge u-v must stay: a degree-2 end means every cycle uses it.
func (c *cover) forced(u, v uint32) bool {
	return len(c.adj[u]) == 2 || len(c.adj[v]) == 2
}

// reversed returns a reversed copy of `line`.
func reversed(line []uint32) []uint32 {
	r := slices.Clone(line)
	slices.Reverse(r)
	return r
}

// endingAt returns line `i` oriented to end at `e`, one of its ends.
func (c *cover) endingAt(i int, e uint32) []uint32 {
	if c.lines[i][len(c.lines[i])-1] == e {
		return slices.Clone(c.lines[i])
	}
	return reversed(c.lines[i])
}

// join merges two lines whose ends touch: line `i` at its end `e` with line `j` at its end `x`. Line `i` keeps them both.
// Function created by claude
func (c *cover) join(i int, e uint32, j int, x uint32) {
	merged := append(c.endingAt(i, e), reversed(c.endingAt(j, x))...)
	c.lines[j] = nil
	c.set(i, merged, true)
}

// tryJoin joins line `i` with another line when an end of `i` touches an end of the other. Reports whether it did.
// Function created by claude
func (c *cover) tryJoin(i int) bool {
	line := c.lines[i]
	for _, e := range []uint32{line[0], line[len(line)-1]} {
		for _, x := range c.adj[e] {
			j := c.owner[x]
			if j != i && (c.pos[x] == 0 || c.pos[x] == len(c.lines[j])-1) {
				c.join(i, e, j, x)
				return true
			}
		}
	}
	return false
}

// tryTake puts, between two consecutive vertices u and w of line `i`, a stretch x … y of another line with x ~ u and
// y ~ w, reversed when needed. What's left of the other line on each side of the stretch stays as its own line.
// Leaves alone the edges a degree-2 end forces. Reports whether it took one.
// Function created by claude
func (c *cover) tryTake(i int) bool {
	line := c.lines[i]
	for k := 0; k+1 < len(line); k++ {
		u, w := line[k], line[k+1]
		if c.forced(u, w) {
			continue
		}
		for _, x := range c.adj[u] {
			j := c.owner[x]
			if j == i {
				continue
			}
			for _, y := range c.adj[w] {
				if c.owner[y] != j {
					continue
				}
				lo, hi := min(c.pos[x], c.pos[y]), max(c.pos[x], c.pos[y])
				if !c.canCut(j, lo, hi) {
					continue
				}

				other := c.lines[j]
				stretch := slices.Clone(other[lo : hi+1])
				if stretch[0] != x {
					slices.Reverse(stretch)
				}
				before, after := slices.Clone(other[:lo]), slices.Clone(other[hi+1:])

				merged := append(append(slices.Clone(line[:k+1]), stretch...), line[k+1:]...)
				c.lines[j] = nil
				c.set(i, merged, true)
				if len(before) > 0 {
					c.set(j, before, true)
				}
				if len(after) > 0 {
					if c.lines[j] == nil {
						c.set(j, after, true)
					} else {
						c.add(after)
					}
				}
				return true
			}
		}
	}
	return false
}

// canCut reports whether the stretch lo … hi of line `j` can come out of it: the edges that hold it in place aren't forced.
func (c *cover) canCut(j, lo, hi int) bool {
	line := c.lines[j]
	if lo > 0 && c.forced(line[lo-1], line[lo]) {
		return false
	}
	if hi+1 < len(line) && c.forced(line[hi], line[hi+1]) {
		return false
	}
	return true
}

// tryExtend grows line `i` at one of its ends `e` into the middle of another line: with e ~ x, it takes the longer side
// of the other line from `x`, and the shorter side stays as its own line. Reports whether it did.
// Function created by claude
func (c *cover) tryExtend(i int) bool {
	line := c.lines[i]
	for _, e := range []uint32{line[0], line[len(line)-1]} {
		for _, x := range c.adj[e] {
			j := c.owner[x]
			if j == i {
				continue
			}
			other, p := c.lines[j], c.pos[x]
			if p == 0 || p == len(other)-1 {
				continue // an end: tryJoin's case
			}

			// Take x … the farther end; cut the edge on the other side of x
			side, rest, cut := other[p:], other[:p], other[p-1]
			if p+1 > len(other)-p {
				side, rest, cut = reversed(other[:p+1]), other[p+1:], other[p+1]
			}
			if c.forced(x, cut) {
				continue
			}

			merged := append(c.endingAt(i, e), side...)
			rest = slices.Clone(rest)
			c.set(i, merged, true)
			c.set(j, rest, true)
			return true
		}
	}
	return false
}

// tryInsert puts the whole line `i` between two consecutive vertices x and y of another line, when one end of `i`
// touches x and the other touches y. Reports whether it did.
// Function created by claude
func (c *cover) tryInsert(i int) bool {
	line := c.lines[i]
	for _, a := range []uint32{line[0], line[len(line)-1]} {
		b := line[0]
		if a == line[0] {
			b = line[len(line)-1]
		}
		for _, x := range c.adj[a] {
			j := c.owner[x]
			if j == i {
				continue
			}
			other, p := c.lines[j], c.pos[x]
			for _, q := range []int{p - 1, p + 1} {
				if q < 0 || q >= len(other) || !c.edge(b, other[q]) || c.forced(x, other[q]) {
					continue
				}

				// x … a … b … other[q], with x before other[q] on the other line
				piece := reversed(c.endingAt(i, a))
				lo := min(p, q)
				if q < p {
					slices.Reverse(piece)
				}
				merged := append(append(slices.Clone(other[:lo+1]), piece...), other[lo+1:]...)
				c.lines[i] = nil
				c.set(j, merged, true)
				return true
			}
		}
	}
	return false
}

// tryRotate is a Pósa rotation at one end of line `i`: with the end t ~ line[p], the stretch after line[p] turns around,
// and line[p+1] becomes the end. Only to an end the line hasn't had since it last changed. Reports whether it rotated.
// Function created by claude
func (c *cover) tryRotate(i int) bool {
	for _, atTail := range []bool{true, false} {
		line := slices.Clone(c.lines[i])
		if !atTail {
			slices.Reverse(line)
		}
		t := line[len(line)-1]
		for _, x := range c.adj[t] {
			if c.owner[x] != i {
				continue
			}
			p := c.pos[x]
			if !atTail {
				p = len(line) - 1 - p
			}
			if p >= len(line)-2 || c.seen[i][line[p+1]] || c.forced(x, line[p+1]) {
				continue
			}

			slices.Reverse(line[p+1:])
			c.set(i, line, false)
			return true
		}
	}
	return false
}

// pStage merges lines with P moves until none applies: the main line first (join, take, extend), then the others
// against each other (join, insert), then rotations to new ends, main first. A merge or a rotation starts over.
// When it stops with one line, it searches every rotation of both ends for a cycle (see closeByRotations).
// Returns whether the cover ends as one line whose ends touch: a Hamiltonian cycle.
// Function created by claude
func (c *cover) pStage(ctx context.Context) (bool, error) {
	for {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if stats != nil {
			stats.Passes++
		}

		m := c.longest()
		line := c.lines[m]
		if len(line) == len(c.adj) && len(line) > 2 && c.edge(line[0], line[len(line)-1]) {
			return true, nil
		}

		if c.tryJoin(m) || c.tryTake(m) || c.tryExtend(m) {
			if stats != nil {
				stats.PMerges++
			}
			continue
		}

		merged := false
		for i, aux := range c.lines {
			if aux != nil && i != m && (c.tryJoin(i) || c.tryInsert(i)) {
				merged = true
				break
			}
		}
		if merged {
			if stats != nil {
				stats.PMerges++
			}
			continue
		}

		rotated := c.tryRotate(m)
		for i, aux := range c.lines {
			if rotated {
				break
			}
			if aux != nil && i != m && len(aux) > 2 {
				rotated = c.tryRotate(i)
			}
		}
		if !rotated {
			if c.count() == 1 {
				return c.closeByRotations(ctx)
			}
			return false, nil
		}
		if stats != nil {
			stats.Rotations++
		}
	}
}

// closeSeam closes the only line, which holds every vertex but whose ends don't touch, by rewiring the window around
// its seam: its last `tn` vertices and its first `hn`, with the line vertices just inside them, line[k-1-tn] and line[hn],
// as anchors. A path from one anchor to the other through the whole window, plus the line between the anchors, is a
// cycle. It tries every split of every window size up to MAX_WINDOW, so it rewires the tail, the head, or both.
// Reports whether the line now closes. Fails with ctx.Err() once `ctx` is done.
// Function created by claude
func (c *cover) closeSeam(ctx context.Context) (bool, error) {
	i := c.longest()
	line := c.lines[i]
	k := len(line)

	for size := 3; size <= MAX_WINDOW && size <= k; size++ {
		for hn := 0; hn <= size-2; hn++ {
			tn := size - 2 - hn
			from, to := k-1-tn, hn
			if to >= from {
				continue
			}

			verts := append(slices.Clone(line[from:]), line[:to+1]...)
			if stats != nil {
				stats.NPTries++
			}
			path, err := hamiltonianPath(ctx, c.adj, line[from], line[to], verts)
			if err != nil {
				return false, err
			}
			if path == nil {
				continue
			}

			// line[to] … line[from], then the path back to just before line[to]
			closed := append(slices.Clone(line[to:from+1]), path[1:len(path)-1]...)
			c.set(i, closed, true)
			return true, nil
		}
	}

	return false, nil
}

// solve merges the lines of `c` with the P stage (see pStage). With `windows`, a single line left whose ends don't touch
// gets one exact try at its seam (see closeSeam). Reports whether the lines close into a Hamiltonian cycle.
// Function created by claude
func (c *cover) solve(ctx context.Context, windows bool) (bool, error) {
	closed, err := c.pStage(ctx)
	if stats != nil {
		stats.LinesAfterP = c.count()
	}
	if err != nil || closed || !windows || c.count() != 1 {
		return closed, err
	}

	closed, err = c.closeSeam(ctx)
	if stats != nil && closed {
		stats.NPMerges++
	}
	return closed, err
}

// tailRotations visits `line` and every line a chain of Pósa rotations at its tail reaches, with the head fixed: with the
// tail t ~ line[p], the stretch after line[p] turns around and line[p+1] becomes the tail. Breadth first, one line per
// distinct tail, up to MAX_ROTATION_TAILS of them, leaving alone the edges a degree-2 end forces. Stops once `visit`
// returns true, and reports whether it did. Fails with ctx.Err() once `ctx` is done.
// Function created by claude
func (c *cover) tailRotations(ctx context.Context, line []uint32, visit func([]uint32) bool) (bool, error) {
	tails := map[uint32]bool{line[len(line)-1]: true}
	queue := [][]uint32{line}
	pos := make([]int, len(c.adj))

	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		cur := queue[0]
		queue = queue[1:]
		if visit(cur) {
			return true, nil
		}

		for k, v := range cur {
			pos[v] = k
		}
		for _, x := range c.adj[cur[len(cur)-1]] {
			p := pos[x]
			if len(tails) >= MAX_ROTATION_TAILS {
				break
			}
			if p >= len(cur)-2 || tails[cur[p+1]] || c.forced(x, cur[p+1]) {
				continue
			}
			tails[cur[p+1]] = true
			next := slices.Clone(cur)
			slices.Reverse(next[p+1:])
			queue = append(queue, next)
		}
	}

	return false, nil
}

// closeByRotations closes the only line, which holds every vertex but whose ends don't touch, through rotations alone:
// for every tail its rotations reach (see tailRotations), it rotates the head with that tail fixed, until the two ends
// touch. Up to MAX_ROTATION_TAILS tails times MAX_ROTATION_TAILS heads, each line O(n) to build.
// Reports whether the line now closes.
// Fails with ctx.Err() once `ctx` is done.
// Function created by claude
func (c *cover) closeByRotations(ctx context.Context) (bool, error) {
	i := c.longest()
	if len(c.lines[i]) != len(c.adj) || len(c.adj) < 3 {
		return false, nil
	}

	var cycle []uint32
	var inner error
	_, err := c.tailRotations(ctx, slices.Clone(c.lines[i]), func(byTail []uint32) bool {
		found, err := c.tailRotations(ctx, reversed(byTail), func(byHead []uint32) bool {
			if c.edge(byHead[0], byHead[len(byHead)-1]) {
				cycle = byHead
				return true
			}
			return false
		})
		inner = err
		return found || err != nil
	})
	if err == nil {
		err = inner
	}
	if err != nil || cycle == nil {
		return false, err
	}

	c.set(i, cycle, true)
	if stats != nil {
		stats.RotationCloses++
	}
	return true, nil
}

// weave builds the cover of `d` and merges its lines (see solve, which `windows` is passed to). Reports whether they
// close into a Hamiltonian cycle.
// Function created by claude
func weave(ctx context.Context, d *dfs.DfsTree, windows bool) (bool, error) {
	c := newCover(d)
	if stats != nil {
		stats.LinesStart = c.count()
		stats.StartLen = uint32(len(c.lines[c.longest()]))
	}

	closed, err := c.solve(ctx, windows)
	if err != nil {
		return false, err
	}

	if stats != nil {
		stats.LinesEnd = c.count()
		stats.LineLen = uint32(len(c.lines[c.longest()]))
		stats.LargestLeft, stats.SmallestLeft = 0, len(c.adj)
		for _, line := range c.lines {
			if line != nil {
				stats.LargestLeft = max(stats.LargestLeft, len(line))
				stats.SmallestLeft = min(stats.SmallestLeft, len(line))
			}
		}
		switch {
		case closed:
			stats.Stop = "closed"
		case c.count() == 1:
			stats.Stop = "open"
		default:
			stats.Stop = "stuck"
		}
	}

	return closed, nil
}

// V5 builds the same Warnsdorff tree and cuts as V4, then turns the tree's branches into free lines, with no parent and
// both ends movable, and merges them: the longest first, then the others against each other, then rotations to close
// the line (see pStage). A line left open gets one exact try at its seam (see closeSeam).
// `false` means "not found", except on a disconnected graph, one with a cut vertex, or one with a 2-vertex cut with
// 3 or more sides, which have none.
// Fails if a vertex has 1 edge or fewer.
// Function created by claude
func V5(ctx context.Context, g graph.Graph) (bool, error) {
	return run(ctx, g, options{windows: true, splits: true, warnsdorff: true, lines: true})
}
