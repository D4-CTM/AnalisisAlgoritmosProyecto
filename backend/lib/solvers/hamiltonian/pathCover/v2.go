package pathcover

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// RESTARTS is how many more roots v2 tries after the first one gets stuck, unless the caller gives another count.
const RESTARTS = 100

// SolverV2 runs core.Solve with up to `restarts` restarts from other roots.
func SolverV2(ctx context.Context, g graph.Graph, restarts int) (core.Outcome, error) {
	return core.Solve(ctx, g, restarts)
}
