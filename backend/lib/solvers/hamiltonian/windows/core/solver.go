// Package core is the exact local search: windows of at most MaxHeldKarpWindow vertices, cut out of the line and the
// pieces around it and solved exactly (backtracking up to MaxDfsWindow vertices, Held–Karp above), whose paths replace
// the stretch of line they came from.
package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Stages returns the starting line, which the windows need something to repair, and the window searches, cheapest
// first.
func Stages() []pathcover.NamedStage {
	return []pathcover.NamedStage{
		{Name: "bfsLine", Run: pathcover.BfsLine}, // the first line and pieces, from a BFS tree
		{Name: "closeWindow", Run: CloseWindow},   // exact search to make a complete line's ends touch
		{Name: "window", Run: Window},             // exact search to fit a piece into a stretch of the line
		{Name: "windowReach", Run: WindowReach},   // the same, with pieces reached through other pieces
	}
}

// Solve builds a Hamiltonian cycle of g with exact window searches alone, from the BFS starting line of the
// highest-degree vertex. It never proves that no cycle exists.
func Solve(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	s, err := pathcover.NewState(g, 0)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}

	s.SetContext(ctx)
	if err := pathcover.Repeat(ctx, s, Stages()); err != nil {
		return pathcover.Outcome{}, err
	}
	return s.Outcome(), nil
}
