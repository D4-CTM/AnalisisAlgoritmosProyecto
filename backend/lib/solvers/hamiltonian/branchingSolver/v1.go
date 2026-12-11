package branchingsolver

import (
	"backend/lib/solvers/hamiltonian/branchingSolver/core"
	"backend/lib/solvers/hamiltonian/share"
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV1 runs the whole pipeline with every stage on: start reading at core.Solve.
func SolverV1(ctx context.Context, g graph.Graph) (share.Outcome, error) {
	return core.Solve(ctx, g, core.DefaultConfig())
}
