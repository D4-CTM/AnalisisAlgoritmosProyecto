package reductions

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	core "backend/lib/solvers/hamiltonian/reductions/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV1 runs core.Solve: the reductions and the split alone.
func SolverV1(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	return core.Solve(ctx, g)
}
