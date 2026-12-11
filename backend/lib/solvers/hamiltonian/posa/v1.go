package posa

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	core "backend/lib/solvers/hamiltonian/posa/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV1 runs core.Solve, Pósa's random rotation-extension, with seed 0.
func SolverV1(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	return core.Solve(ctx, g, 0)
}
