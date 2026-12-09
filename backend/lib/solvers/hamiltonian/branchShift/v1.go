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
// since the line last grew. Stops when every reachable tail was seen: the line got no longer and didn't close.
// Function created by claude
func walk(ctx context.Context, d *dfs.DfsTree) (bool, error) {
	n := uint32(len(d.Adj))
	seen := make([]bool, n)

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
// `false` means "not found", except on a disconnected graph, which has none.
// Fails if a vertex has 1 edge or fewer.
func V1(ctx context.Context, g graph.Graph) (bool, error) {
	d, err := dfs.RunDfs(g, 0, 1)
	if err != nil {
		return false, err
	}

	if uint32(len(d.Order)) < g.Vertices() {
		if stats != nil {
			stats.Stop = "disconnected"
		}
		return false, nil
	}

	return walk(ctx, d)
}
