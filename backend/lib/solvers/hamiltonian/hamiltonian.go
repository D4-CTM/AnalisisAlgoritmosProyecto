// Package hamiltonian groups the Hamiltonian cycle solvers (bruteForce, heldKarp, posa, reductions, pathCover, windows,
// branchingSolver). pathCover/core holds the State the line-based solvers work on, and each of them imports it from
// there.
package hamiltonian

import (
	"backend/lib/solvers"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Wraps a solver that only needs the graph into a solvers.SolverFunc taking a single argument: the graph.Graph.
func GraphOnly(solve func(context.Context, graph.Graph) (bool, error)) solvers.SolverFunc {
	return func(ctx context.Context, args ...any) (bool, error) {
		g, err := solvers.Arg[graph.Graph](args, 0)
		if err != nil {
			return false, err
		}

		return solve(ctx, g)
	}
}
