package branchshift

import (
	"backend/lib/structures/dfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
)

// Most vertices a repair window holds, the vertex being placed included: the search in it is exponential
const MAX_WINDOW = 12

// repair places one vertex off the line on it. For a vertex `x`, the window is the line stretch between x's first and
// last neighbours on the line, plus `x`. hamiltonianPath looks for a path from the window's first line vertex to its
// last (anywhere when the window reaches the tail) through all of it, and Splice puts the path on the line.
// With no path, the window widens by one line vertex at each end, up to MAX_WINDOW vertices.
// Reports whether a vertex was placed. Fails with ctx.Err() once `ctx` is done.
// Function created by claude
func repair(ctx context.Context, d *dfs.DfsTree) (bool, error) {
	line, pos := d.Line()
	tail := uint32(len(line)) - 1
	if stats != nil {
		stats.Untouched, stats.TooWide, stats.NoPath = 0, 0, 0
	}

	for x := range uint32(len(d.Adj)) {
		if pos[x] != dfs.OFF_LINE {
			continue
		}

		lo, hi, touches := tail, uint32(0), false
		for _, y := range d.Adj[x] {
			if pos[y] != dfs.OFF_LINE {
				lo, hi, touches = min(lo, pos[y]), max(hi, pos[y]), true
			}
		}
		if !touches {
			if stats != nil {
				stats.Untouched++
			}
			continue
		}
		if hi-lo+2 > MAX_WINDOW {
			if stats != nil {
				stats.TooWide++
			}
			continue
		}

		for hi-lo+2 <= MAX_WINDOW {
			// One line vertex can't be both ends of the path, unless the window reaches the tail and may end anywhere
			if lo < hi || hi == tail {
				to := line[hi]
				if hi == tail {
					to = ANY_END
				}

				verts := append(slices.Clone(line[lo:hi+1]), x)
				path, err := hamiltonianPath(ctx, d.Adj, line[lo], to, verts)
				if err != nil {
					return false, err
				}
				if path != nil && d.Splice(path) {
					return true, nil
				}
			}

			if lo == 0 && hi == tail {
				break
			}
			if lo > 0 {
				lo--
			}
			if hi < tail {
				hi++
			}
		}
		if stats != nil {
			stats.NoPath++
		}
	}

	return false, nil
}

// closeWindow closes a complete line whose tail doesn't touch the root. The window is the line's last stretch,
// line[lo … tail]: hamiltonianPath looks for a path from line[lo] through all of it that ends on a neighbour of the root,
// and Splice puts it on the line, so the tail touches the root. With no path, the window widens backwards by one line
// vertex, up to MAX_WINDOW vertices. The head stays put: it's the root.
// Reports whether the line now closes. Fails with ctx.Err() once `ctx` is done.
// Function created by claude
func closeWindow(ctx context.Context, d *dfs.DfsTree) (bool, error) {
	line, pos := d.Line()
	tail := uint32(len(line)) - 1

	for lo := tail - min(tail, 1); tail-lo+1 <= MAX_WINDOW; lo-- {
		for _, r := range d.Adj[d.Root] {
			if pos[r] <= lo || pos[r] == dfs.OFF_LINE {
				continue
			}

			path, err := hamiltonianPath(ctx, d.Adj, line[lo], r, line[lo:])
			if err != nil {
				return false, err
			}
			if path != nil && d.Splice(path) {
				return true, nil
			}
		}

		if lo == 0 {
			break
		}
	}

	return false, nil
}

// V2 is V1 plus window repair: when the line can't grow or rotate to a new tail, it places a vertex off the line on it
// through an exact search on a small window of the line (see repair). When the line is complete but its tail doesn't
// touch the root, it rewires the line's last stretch so it does (see closeWindow).
// `false` means "not found", except on a disconnected graph or one with a cut vertex, which have none.
// Fails if a vertex has 1 edge or fewer.
// Function created by claude
func V2(ctx context.Context, g graph.Graph) (bool, error) {
	return run(ctx, g, options{windows: true})
}
