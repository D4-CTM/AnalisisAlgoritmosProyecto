package branchingsolver

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// SolverV2 is SolverV1 with the hubs last: each try builds the line without the edges of the hubs first, and lets the
// hubs in once that build is stuck. On a graph without hubs it is SolverV1.
func SolverV2(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	cfg := DefaultConfig()
	cfg.HubsLast = true
	return Solve(ctx, g, cfg)
}
