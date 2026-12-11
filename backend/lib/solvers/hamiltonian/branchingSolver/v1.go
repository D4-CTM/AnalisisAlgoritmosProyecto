package branchingsolver

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV1 runs the whole pipeline with every stage on: start reading at Solve.
func SolverV1(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	return Solve(ctx, g, DefaultConfig())
}
