// The path cover's solver: a starting line and pieces from a BFS tree, grown into one cycle by Pósa extension
// and rotation and segment insertion (Take), restarting from other roots when it gets stuck.

package core

import (
	"backend/lib/structures/graphs/graph"
	"context"
)

// Solve builds a Hamiltonian cycle of g with the path-cover moves alone, from the highest-degree vertex and then up to
// `restarts` other roots. The moves run cheapest first, and whenever one makes progress the cheapest runs again. It
// never proves that no cycle exists.
func Solve(ctx context.Context, g graph.Graph, restarts int) (Outcome, error) {
	s, err := NewState(g, 0)
	if err != nil {
		return Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return Outcome{}, err
	}

	s.SetContext(ctx)
	for try := 0; ; try++ {
		for ctx.Err() == nil && !s.CloseIfDone() &&
			(BfsLine(s) || Extend(s) || Take(s) || Rotate(s)) {
		}
		if ctx.Err() != nil {
			return Outcome{}, ctx.Err()
		}
		if s.Status != NotFound || try >= restarts {
			return s.Outcome(), nil
		}

		s.Restart()
	}
}
