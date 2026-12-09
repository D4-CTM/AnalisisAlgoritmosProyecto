package branchshift

import (
	"backend/lib/structures/dfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
)

// take inserts between the line vertex `v` and its line son `s` a stretch of a branch off the line,
// trying every pair of their neighbours. Leaves the edge v-s alone when a degree-2 end forces it.
func take(d *dfs.DfsTree, v, s uint32) bool {
	if d.IsForceEdge(v) || d.IsForceEdge(s) {
		return false
	}

	line := d.Branch[d.Root]
	for _, x := range d.Adj[v] {
		if d.Branch[x] == line {
			continue
		}
		for _, y := range d.Adj[s] {
			if d.Branch[y] == d.Branch[x] && d.TryMove(v, s, x, y) == v {
				return true
			}
		}
	}

	return false
}

// hangUnder hangs, under the line's tail `t`, the first branch off the line that touches it.
func hangUnder(d *dfs.DfsTree, t uint32) bool {
	line := d.Branch[d.Root]
	for _, x := range d.Adj[t] {
		if d.Branch[x] != line && d.Hang(t, x) {
			return true
		}
	}

	return false
}

// rotateToUnseen rotates the line on a line neighbour of its tail `t`, so the new tail is a vertex not in `seen`.
// Leaves alone the line edges a degree-2 end forces.
func rotateToUnseen(d *dfs.DfsTree, t uint32, seen []bool) bool {
	line := d.Branch[d.Root]
	for _, b := range d.Adj[t] {
		if b == d.Parent[t] || d.Branch[b] != line || d.IsForceEdge(b) {
			continue
		}

		s, ok := d.VertexFamily(b).Child.Get()
		if !ok || seen[s] || d.IsForceEdge(s) {
			continue
		}

		d.RotateTail(b)
		return true
	}

	return false
}

// lineTail walks the line from the root and returns its last vertex and how many vertices it holds.
// Function created by claude
func lineTail(d *dfs.DfsTree) (uint32, uint32) {
	t, length := d.Root, uint32(1)
	for s, ok := d.VertexFamily(t).Child.Get(); ok; s, ok = d.VertexFamily(t).Child.Get() {
		t = s
		length++
	}

	return t, length
}

// walk grows the line (the root's branch) until it holds every vertex and its tail touches the root.
// Takes and hangs make the line longer, so they run first. When neither fits, a rotation moves the tail to one not seen
// since the line last grew. With `windows`, a line that can't rotate to a new tail gets a vertex off it placed by repair,
// or, when it's complete, its last stretch rewired by closeWindow so it closes.
// Stops when every reachable tail was seen and nothing more can join: the line got no longer and didn't close.
// Function created by claude
func walk(ctx context.Context, d *dfs.DfsTree, windows bool) (bool, error) {
	n := uint32(len(d.Adj))
	seen := make([]bool, n)
	if stats != nil {
		_, stats.StartLen = lineTail(d)
	}

	for {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if stats != nil {
			stats.Passes++
		}

		grew := false
		v := d.Root
		for s, ok := d.VertexFamily(v).Child.Get(); ok; s, ok = d.VertexFamily(v).Child.Get() {
			if take(d, v, s) {
				grew = true
				if stats != nil {
					stats.Takes++
				}
				continue
			}
			v = s
		}

		t, length := lineTail(d)
		if length < n && hangUnder(d, t) {
			grew = true
			if stats != nil {
				stats.Hangs++
			}
		}
		if grew {
			clear(seen)
			continue
		}

		if stats != nil {
			stats.LineLen = length
		}
		if length == n && slices.Contains(d.Adj[d.Root], t) {
			if stats != nil {
				stats.Stop = "closed"
			}
			return true, nil
		}

		seen[t] = true
		if !rotateToUnseen(d, t, seen) {
			if windows && length < n {
				repaired, err := repair(ctx, d)
				if err != nil {
					return false, err
				}
				if repaired {
					if stats != nil {
						stats.Repairs++
					}
					clear(seen)
					continue
				}
			}
			if windows && length == n {
				closed, err := closeWindow(ctx, d)
				if err != nil {
					return false, err
				}
				if closed {
					if stats != nil {
						stats.Closes++
					}
					continue
				}
			}
			if stats != nil {
				stats.Stop = "stuck"
			}
			return false, nil
		}
		if stats != nil {
			stats.Rotations++
		}
	}
}

// V1 looks for a Hamiltonian cycle in `g` by growing one line from vertex 0 through a DFS tree.
// `false` means "not found", except on a disconnected graph or one with a cut vertex, which have none.
// Fails if a vertex has 1 edge or fewer.
func V1(ctx context.Context, g graph.Graph) (bool, error) {
	return run(ctx, g, options{})
}

// What run turns on. Each version adds to the one before it
type options struct {
	windows    bool // exact windows: repair and closeWindow when the walk gets stuck (V2), closeSeam on an open line (V5)
	splits     bool // split at 2-vertex cuts before the walk (V3)
	warnsdorff bool // build the tree with RunWarnsdorff (V4)
	lines      bool // merge the tree's branches as free lines (weave) instead of walking the root's branch (V5)
	propagate  bool // delete the edges no cycle can use before the tree (propagate), and solve what's left (V6)
}

// run builds the DFS tree of `g` from vertex 0, answers false on a disconnected graph or one with a cut vertex,
// and otherwise walks the line (see walk), or with `lines` weaves the branches together (see weave). With `splits`,
// a 2-vertex cut found before that answers false when it has 3 or more sides, and splits the graph when it has 2
// (see splitAt). With `warnsdorff`, the tree comes from RunWarnsdorff instead of RunDfs, so the line starts longer.
func run(ctx context.Context, g graph.Graph, opts options) (bool, error) {
	build := dfs.RunDfs
	if opts.warnsdorff {
		build = dfs.RunWarnsdorff
	}
	d, err := build(g, 0, 1)
	if err != nil {
		return false, err
	}

	if opts.propagate {
		left, decided, found, err := propagate(ctx, d.Adj)
		if err != nil {
			return false, err
		}
		if decided {
			if stats != nil {
				stats.Stop = "forced"
				if found {
					stats.Stop = "closed"
				}
			}
			return found, nil
		}
		if g, err = graphOf(left); err != nil {
			return false, err
		}
		if d, err = build(g, 0, 1); err != nil {
			return false, err
		}
	}

	if uint32(len(d.Order)) < g.Vertices() {
		if stats != nil {
			stats.Stop = "disconnected"
		}
		return false, nil
	}

	if _, ok := d.CutVertex(); ok {
		if stats != nil {
			stats.Stop = "cut"
		}
		return false, nil
	}

	if opts.splits {
		if a, b, ok := d.CutPair(); ok {
			parts := sides(d, a, b)
			if len(parts) >= 3 {
				if stats != nil {
					stats.Stop = "tough"
				}
				return false, nil
			}
			if len(parts) == 2 {
				return splitAt(ctx, d, a, b, parts, opts)
			}
		}
	}

	if opts.lines {
		return weave(ctx, d, opts.windows)
	}
	return walk(ctx, d, opts.windows)
}
