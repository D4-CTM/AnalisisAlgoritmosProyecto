// Package core is the exact local search: windows of at most MaxHeldKarpWindow vertices, cut out of the line and the
// pieces around it and solved exactly (backtracking up to MaxDfsWindow vertices, Held–Karp above), whose paths replace
// the stretch of line they came from.
package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Solve builds a Hamiltonian cycle of g with exact window searches alone, from the BFS starting line of the
// highest-degree vertex. The searches run cheapest first, and whenever one makes progress the cheapest runs again. It
// never proves that no cycle exists.
func Solve(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	s, err := pathcover.NewState(g, 0)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}

	s.SetContext(ctx)
	for ctx.Err() == nil && !s.CloseIfDone() &&
		(pathcover.BfsLine(s) || CloseWindow(s) || Window(s)) {
	}
	if err := ctx.Err(); err != nil {
		return pathcover.Outcome{}, err
	}

	return s.Outcome(), nil
}
