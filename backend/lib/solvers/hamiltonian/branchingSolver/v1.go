package branchingsolver

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	reductions "backend/lib/solvers/hamiltonian/reductions/core"
	windows "backend/lib/solvers/hamiltonian/windows/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// RESTARTS is how many more roots the build tries after the first one gets stuck, unless the caller gives another count.
const RESTARTS = 100

// SolverV1 is the whole solver, top to bottom:
//  1. reduce: remove edges no Hamiltonian cycle can use, or prove there is no cycle;
//  2. build: grow one line through every vertex, repairing it when it gets stuck, until its ends touch, starting over
//     from new roots, up to `restarts` times, when it stays stuck. The first line and pieces come from a BFS tree (pathcover.BfsLine).
//
// The line starts from the vertex of highest degree, and every random choice comes from seed 0.
func SolverV1(ctx context.Context, g graph.Graph, restarts int) (pathcover.Outcome, error) {
	s, err := run(ctx, g, pathcover.BfsLine, restarts)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	return s.Outcome(), nil
}

// run builds the State of g and solves it, with `start` laying the first line and pieces of every try, so every version
// runs the same code. On an error from the search (a timeout) it still returns the State, so its stats show how far
// the run got.
func run(ctx context.Context, g graph.Graph, start func(*pathcover.State) bool, restarts int) (*pathcover.State, error) {
	s, err := pathcover.NewState(g, 0)
	if err != nil {
		return nil, err
	}
	if err := s.CheckDegrees(); err != nil {
		return nil, err
	}

	return s, solve(ctx, s, start, restarts)
}

// solve runs the two steps on s: reduce, then build from `start` with up to `restarts` restarts.
func solve(ctx context.Context, s *pathcover.State, start func(*pathcover.State) bool, restarts int) error {
	if err := reductions.Reduce(ctx, s); err != nil || s.Status != pathcover.NotFound {
		return err
	}

	return build(ctx, s, start, restarts)
}

// build lays the first line and pieces with `start`, then grows the line with the path-cover moves and the window
// searches, the cheapest first, until it closes or no move applies; whenever one makes progress the cheapest runs
// again. Then it starts over from a root drawn from s.Rand, up to `restarts` more times.
func build(ctx context.Context, s *pathcover.State, start func(*pathcover.State) bool, restarts int) error {
	for try := 0; ; try++ {
		for ctx.Err() == nil && !s.CloseIfDone() && s.Status == pathcover.NotFound &&
			(start(s) || // the first line and pieces, once per try
				pathcover.Extend(s) || // append a piece at an end of the line
				pathcover.Take(s) || // insert a stretch of a piece between two line vertices
				windows.CloseWindow(s) || // exact search to make a complete line's ends touch
				pathcover.Rotate(s) || // Pósa rotation: same line, new end
				pathcover.CloseRotations(s) || // every Pósa rotation of a complete line, once Rotate runs out
				windows.Window(s)) { // exact search to fit a piece into a stretch of the line
		}
		if ctx.Err() != nil || s.Status != pathcover.NotFound || try >= restarts {
			return ctx.Err()
		}

		s.Restart()
	}
}
