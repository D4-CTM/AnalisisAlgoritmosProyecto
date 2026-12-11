package branchingsolver

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	reductions "backend/lib/solvers/hamiltonian/reductions/core"
	windows "backend/lib/solvers/hamiltonian/windows/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// COMPACT_RESTARTS is how many more roots the compact version's build tries after the first one gets stuck.
const COMPACT_RESTARTS = 100

// SolverCompact is SolverV1 written as plain calls, with no stage lists, Config or callbacks, so it reads top to
// bottom: reduce, split, build. It gives the same answers as SolverV1.
func SolverCompact(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	s, err := pathcover.NewState(g, 0)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}

	if err := compactSolve(ctx, s); err != nil {
		return pathcover.Outcome{}, err
	}
	return s.Outcome(), nil
}

// compactSolve reduces s, then splits it at a 2-vertex cut, and when the split doesn't settle it, builds the line.
func compactSolve(ctx context.Context, s *pathcover.State) error {
	s.SetContext(ctx)
	if err := compactReduce(ctx, s); err != nil || s.Status != pathcover.NotFound {
		return err
	}

	if settled, err := compactSplit(ctx, s); settled || err != nil {
		return err
	}

	return compactBuild(ctx, s)
}

// compactReduce runs the reductions until none of them changes anything. Each one returns true when it removes an edge
// or settles the answer, and the || chain stops at the first that does, so the cheap ones always run again first.
func compactReduce(ctx context.Context, s *pathcover.State) error {
	for ctx.Err() == nil && !s.CloseIfDone() && s.Status == pathcover.NotFound {
		progress := reductions.Propagate(s) || reductions.CutVertex(s) || reductions.TwoCut(s)
		if !progress {
			break
		}
	}

	return ctx.Err()
}

// compactSplit solves s through its most balanced 2-vertex cut, the smaller side first: see reductions.Split. It
// reports whether the split settled s; when the smaller side isn't found, only the bigger side's reductions run, and s
// is left to its own build.
func compactSplit(ctx context.Context, s *pathcover.State) (bool, error) {
	a, b, sides, ok := reductions.BalancedCut(s)
	if !ok {
		return false, nil
	}

	small := reductions.ChildState(s, a, b, sides[0], 0)
	if err := compactSolve(ctx, small); err != nil {
		return true, err
	}
	if small.Status == pathcover.ProvenNone {
		s.Status = pathcover.ProvenNone
		return true, nil
	}

	big := reductions.ChildState(s, a, b, sides[1], 0)
	if small.Status == pathcover.NotFound {
		big.SetContext(ctx)
		if err := compactReduce(ctx, big); err != nil {
			return true, err
		}
		if big.Status == pathcover.ProvenNone {
			s.Status = pathcover.ProvenNone
			return true, nil
		}
		return false, nil
	}

	if err := compactSolve(ctx, big); err != nil {
		return true, err
	}
	switch big.Status {
	case pathcover.ProvenNone:
		s.Status = pathcover.ProvenNone
	case pathcover.Found:
		s.Status = pathcover.Found
		s.Cycle = reductions.Stitch(small, big)
	}

	return true, nil
}

// compactBuild grows the line with the path-cover moves and the window searches, the cheapest first, until it closes
// or no move applies; then it starts over from a root drawn from s.Rand, up to COMPACT_RESTARTS more times.
func compactBuild(ctx context.Context, s *pathcover.State) error {
	for try := 0; ; try++ {
		for ctx.Err() == nil && !s.CloseIfDone() && s.Status == pathcover.NotFound {
			progress := pathcover.BfsLine(s) ||
				pathcover.Extend(s) ||
				pathcover.Take(s) ||
				pathcover.Give(s) ||
				windows.CloseWindow(s) ||
				pathcover.Rotate(s) ||
				windows.Window(s) ||
				windows.WindowReach(s)
			if !progress {
				break
			}
		}
		if ctx.Err() != nil || s.Status != pathcover.NotFound || try >= COMPACT_RESTARTS {
			return ctx.Err()
		}

		s.Line, s.Pieces, s.RotatedEnds = nil, nil, nil
		s.Start()
		s.Root = uint32(s.Rand.IntN(s.N))
	}
}
