package windowheldkarp

import (
	core "backend/lib/solvers/hamiltonian/windows/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Largest graph SolverV1 accepts.
const MAX_VERTICES = core.MaxHeldKarpWindow

// Reports whether `g` has a Hamiltonian cycle with the windows' Held–Karp search run on the whole graph as one window.
// Fails on graphs with fewer than 3 or more than MAX_VERTICES vertices, on a vertex with 1 or fewer edges, or with
// ctx.Err() once `ctx` is done.
func SolverV1(ctx context.Context, g graph.Graph) (bool, error) {
	return core.SolveCycle(ctx, g, true)
}
