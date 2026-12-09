// Package clique groups the k-clique solvers (bronKerbosch, and the heuristic solvers added next).
package clique

import (
	"backend/lib/solvers"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Wraps a k-clique solver into a solvers.SolverFunc taking:
//   - args[0]: `g` (graph.Graph) — the undirected graph to search.
//   - args[1]: `k` (uint32) — target clique size (must be >= 1).
//   - args[2]: `out` (*[]uint32, optional) — filled with the `k` vertex indices when a clique is found.
func GraphAndK(solve func(context.Context, graph.Graph, uint32, *[]uint32) (bool, error)) solvers.SolverFunc {
	return func(ctx context.Context, args ...any) (bool, error) {
		g, err := solvers.Arg[graph.Graph](args, 0)
		if err != nil {
			return false, err
		}

		k, err := solvers.Arg[uint32](args, 1)
		if err != nil {
			return false, err
		}

		out, err := solvers.OptArg[*[]uint32](args, 2)
		if err != nil {
			return false, err
		}

		return solve(ctx, g, k, out)
	}
}
