package heldkarp

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/bits"
)

// Largest graph SolverV1 accepts. The table takes 2^(n-1) * 4 bytes (28 vertices ≈ 512 MB).
const MAX_VERTICES = 28

// Held–Karp dynamic programming over vertex subsets, in O(2^n * n) time and O(2^n) memory.
//
// Vertex 0 is the fixed start, so subsets only range over vertices 1..n-1, stored as bit v-1.
// ends[mask] holds a bit for every vertex `v` in `mask` such that some path starts at 0,
// visits exactly the vertices of `mask` and ends at `v`. A cycle exists when one of the ends
// of the full mask is connected back to 0.
//
// Any graph kind is accepted: it is converted to a BitMapGraph first.
// Fails on graphs with fewer than 3 or more than MAX_VERTICES vertices, or with ctx.Err() once `ctx` is done.
func SolverV1(ctx context.Context, g graph.Graph) (bool, error) {
	verts := g.Vertices()

	if verts == 1 {
		return false, fmt.Errorf("Single node graph")
	}

	if verts < 3 {
		return false, fmt.Errorf("Hamiltonian cycle graph's require at least 3 nodes")
	}

	if verts > MAX_VERTICES {
		return false, fmt.Errorf("Held-Karp supports at most %d nodes, got %d", MAX_VERTICES, verts)
	}

	bmg, err := graph.ToBitMap(g)
	if err != nil {
		return false, err
	}

	// With at most MAX_VERTICES vertices every row is a single word, so row `v` is BitMap[v].
	// Shifting out bit 0 drops vertex 0 and leaves vertex v at bit v-1.
	// adj[i]: neighbors of vertex i+1 among 1..n-1. start: neighbors of vertex 0.
	m := verts - 1
	start := uint32(bmg.BitMap[0] >> 1)
	adj := make([]uint32, m)
	for i := range m {
		adj[i] = uint32(bmg.BitMap[i+1] >> 1)
	}

	full := uint32(1)<<m - 1
	ends := make([]uint32, full+1)

	for mask := uint32(1); mask <= full; mask++ {
		if mask&0xFFFF == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}

		// A path over `mask` can end at `v` if a path over mask\{v} ends next to `v`.
		// The single-vertex case is a path 0 → v, so it reads `start` instead.
		var set uint32
		for rest := mask; rest != 0; rest &= rest - 1 {
			v := uint32(bits.TrailingZeros32(rest))
			bit := uint32(1) << v

			prev := mask ^ bit
			if prev == 0 {
				set |= start & bit
			} else if ends[prev]&adj[v] != 0 {
				set |= bit
			}
		}
		ends[mask] = set
	}

	return ends[full]&start != 0, nil
}
