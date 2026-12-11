package pathcover

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// RESTARTS is how many more roots v2 tries after the first one gets stuck.
const RESTARTS = 100

// SolverV2 runs core.Solve with up to RESTARTS restarts from other roots.
func SolverV2(ctx context.Context, g graph.Graph) (core.Outcome, error) {
	return core.Solve(ctx, g, RESTARTS)
}
