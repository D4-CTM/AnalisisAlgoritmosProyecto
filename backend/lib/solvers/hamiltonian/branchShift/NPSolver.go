package branchshift

import (
	"backend/lib/structures/dfs"
	"context"
	"fmt"
)

// Pass as hamiltonianPath's `to` to let the path end on any vertex
const ANY_END = dfs.OFF_LINE

// hamiltonianPath looks for a path that starts at `from`, visits every vertex of `verts` exactly once using only the
// edges of `adj` between them, and ends at `to` (anywhere with ANY_END). `verts` must hold `from` and `to`.
// Returns the path, or nil when there is none.
// Fails when `verts` holds a repeat, when `from` or `to` isn't in it, or with ctx.Err() once `ctx` is done.
func hamiltonianPath(ctx context.Context, adj [][]uint32, from, to uint32, verts []uint32) ([]uint32, error) {
	// Holds only the window's vertices: true once the vertex is on the path
	seen := make(map[uint32]bool, len(verts))
	for _, v := range verts {
		if _, ok := seen[v]; ok {
			return nil, fmt.Errorf("Vertex #%d is repeated in the window", v)
		}
		seen[v] = false
	}
	if _, ok := seen[from]; !ok {
		return nil, fmt.Errorf("Start vertex #%d isn't in the window", from)
	}
	if _, ok := seen[to]; !ok && to != ANY_END {
		return nil, fmt.Errorf("End vertex #%d isn't in the window", to)
	}

	seen[from] = true
	return extendPath(ctx, adj, seen, []uint32{from}, to)
}

// extendPath grows `path` from its last vertex through every vertex of `seen` not yet on it, ending at `to`
// (anywhere with ANY_END). `to` only goes last. Returns the full path, or nil when there is none.
func extendPath(ctx context.Context, adj [][]uint32, seen map[uint32]bool, path []uint32, to uint32) ([]uint32, error) {
	if len(path) == len(seen) {
		if to == ANY_END || path[len(path)-1] == to {
			return path, nil
		}
		return nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	for _, x := range adj[path[len(path)-1]] {
		visited, inWindow := seen[x]
		if !inWindow || visited || (x == to && len(path) < len(seen)-1) {
			continue
		}

		seen[x] = true
		if found, err := extendPath(ctx, adj, seen, append(path, x), to); err != nil || found != nil {
			return found, err
		}
		seen[x] = false
	}

	return nil, nil
}
