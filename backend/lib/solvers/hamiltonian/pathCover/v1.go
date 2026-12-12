package pathcover

import (
	core "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV1 runs core.Solve from the highest-degree vertex only.
func SolverV1(ctx context.Context, g graph.Graph) (core.Outcome, error) {
	return core.Solve(ctx, g, 0)
}
