package coreswap

import (
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV1 with per-phase instrumentation enabled for benchmarks.
// When CORE_SWAP_STATS is set, prints one JSON line to stderr on return (see runStats).
// Returns the exact same answers as SolverV1; not safe for concurrent calls because stats are package-level.
func DebugV1(ctx context.Context, g graph.Graph, k uint32, out *[]uint32) (found bool, err error) {
	statsOn = statsEnv
	defer func() { statsOn = false }()

	if statsOn {
		var verts, edges uint32
		if g != nil {
			verts = g.Vertices()
			edges = g.Edges()
		}
		stats = runStats{
			Vertices: verts,
			Edges:    edges,
			K:        k,
			Phase:    "trivial",
		}
		defer func() { printStats(found, err) }()
	}

	return SolverV1(ctx, g, k, out)
}
