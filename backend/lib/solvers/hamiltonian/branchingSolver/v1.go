package branchingsolver

import (
	"backend/lib/solvers/hamiltonian/branchingSolver/core"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV1 runs the whole pipeline with every stage on: start reading at core.Solve.
func SolverV1(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	return core.Solve(ctx, g, core.DefaultConfig())
}
