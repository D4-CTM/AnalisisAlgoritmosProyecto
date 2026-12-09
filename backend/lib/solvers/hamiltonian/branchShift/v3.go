package branchshift

import (
	"backend/lib/structures/dfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
)

// sides returns the connected parts the graph splits into once `a` and `b` are removed.
// Function created by claude
func sides(d *dfs.DfsTree, a, b uint32) [][]uint32 {
	seen := make([]bool, len(d.Adj))
	seen[a], seen[b] = true, true

	var parts [][]uint32
	for s := range uint32(len(d.Adj)) {
		if seen[s] {
			continue
		}

		seen[s] = true
		part := []uint32{s}
		for head := 0; head < len(part); head++ {
			for _, x := range d.Adj[part[head]] {
				if !seen[x] {
					seen[x] = true
					part = append(part, x)
				}
			}
		}
		parts = append(parts, part)
	}

	return parts
}

// piece builds the graph of one side of the cut {a, b}: the vertices of `side`, then `a`, `b`, and a dummy vertex
// adjacent only to `a` and `b`. It has a Hamiltonian cycle exactly when `side` has a path from `a` to `b` through it.
// Function created by claude
func piece(d *dfs.DfsTree, side []uint32, a, b uint32) (graph.Graph, error) {
	verts := append(slices.Clone(side), a, b)
	k := uint32(len(verts))

	local := make(map[uint32]uint32, k)
	for i, v := range verts {
		local[v] = uint32(i)
	}

	g, err := graph.NewEmpty(k+1, graph.BIT_MAP)
	if err != nil {
		return nil, err
	}
	for i, v := range verts {
		for _, x := range d.Adj[v] {
			if j, ok := local[x]; ok && uint32(i) < j {
				g.AddEdge(uint32(i), j, 1)
			}
		}
	}
	g.AddEdge(k, k-2, 1)
	g.AddEdge(k, k-1, 1)

	return g, nil
}

// splitAt solves the graph of `d` through its cut {a, b}, which splits it into the two `parts`: a cycle crosses from
// one part to the other through `a` and back through `b`, so it exists exactly when each part's piece (see piece) has
// one. Each piece is solved by run with the same `opts`, so it splits again when it can.
// Function created by claude
func splitAt(ctx context.Context, d *dfs.DfsTree, a, b uint32, parts [][]uint32, opts options) (bool, error) {
	if stats != nil {
		stats.Splits++
	}

	for _, part := range parts {
		g, err := piece(d, part, a, b)
		if err != nil {
			return false, err
		}

		found, err := run(ctx, g, opts)
		if err != nil || !found {
			return false, err
		}
	}

	return true, nil
}

// V3 is V2 that first splits the graph at its 2-vertex cuts: a cut with 3 or more sides proves there's no cycle, and
// one with 2 leaves two smaller pieces, each solved on its own (see splitAt).
// `false` means "not found", except on a disconnected graph, one with a cut vertex, or one with a 2-vertex cut with
// 3 or more sides, which have none.
// Fails if a vertex has 1 edge or fewer.
// Function created by claude
func V3(ctx context.Context, g graph.Graph) (bool, error) {
	return run(ctx, g, options{windows: true, splits: true})
}
