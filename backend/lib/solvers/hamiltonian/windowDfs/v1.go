package windowdfs

import (
	core "backend/lib/solvers/hamiltonian/windows/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Largest graph SolverV1 accepts.
const MAX_VERTICES = core.MaxCycleDfs

// Reports whether `g` has a Hamiltonian cycle with the windows' backtracking search run on the whole graph as one window.
// Fails on graphs with fewer than 3 or more than MAX_VERTICES vertices, on a vertex with 1 or fewer edges, or with
// ctx.Err() once `ctx` is done.
func SolverV1(ctx context.Context, g graph.Graph) (bool, error) {
	return core.SolveCycle(ctx, g, false)
}
