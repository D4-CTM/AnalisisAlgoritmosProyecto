package windows

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	core "backend/lib/solvers/hamiltonian/windows/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV1 runs core.Solve: the BFS starting line and the window searches alone.
func SolverV1(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	return core.Solve(ctx, g)
}
