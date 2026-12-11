// Package hamiltonian groups the Hamiltonian cycle solvers (bruteForce, heldKarp, branchingSolver, posa); share holds
// what branchingSolver and posa have in common.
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
