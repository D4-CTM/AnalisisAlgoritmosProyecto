package posa

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// STEP_FACTOR bounds a run at STEP_FACTOR·n² steps, so a graph it can't close ends as NotFound instead of running
// until the timeout.
const STEP_FACTOR = 10

// SolverV1 runs Solve with seed 0.
func SolverV1(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	return Solve(ctx, g, 0)
}

// Solve is Pósa's rotation-extension with random choices, the community baseline, on the same State as the branching
// solver. It starts at a random vertex; while the tail has a neighbour off the line it appends a random one, and
// otherwise it rotates the tail on a random pivot. It never proves that no cycle exists.
func Solve(ctx context.Context, g graph.Graph, seed uint64) (pathcover.Outcome, error) {
	s, err := pathcover.NewState(g, seed)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}

	start := uint32(s.Rand.IntN(s.N))
	s.AppendLine(s.CutStretch(s.PieceOf[start], 0, 0))

	for step := 0; step < STEP_FACTOR*s.N*s.N && !s.CloseIfDone(); step++ {
		if step&pathcover.CtxCheckMask == 0 {
			if err := ctx.Err(); err != nil {
				return pathcover.Outcome{}, err
			}
		}

		last := len(s.Line) - 1
		tail := s.Line[last]

		// Extension: a neighbour off the line becomes the new tail.
		if u, ok := randomNeighbour(s, tail, func(u uint32) bool { return s.PieceOf[u] != pathcover.NoIndex }); ok {
			s.AppendLine(s.CutStretch(s.PieceOf[u], 0, 0))
			continue
		}

		// Rotation: every neighbour is on the line, and a tail of degree 2 or more has one before its predecessor.
		u, _ := randomNeighbour(s, tail, func(u uint32) bool { return s.PieceOf[u] == pathcover.NoIndex && int(s.Pos[u]) < last-1 })
		s.ReverseLine(int(s.Pos[u])+1, last)
	}

	return s.Outcome(), nil
}

// randomNeighbour picks one of v's neighbours that keep accepts, uniformly, without building a list.
func randomNeighbour(s *pathcover.State, v uint32, keep func(u uint32) bool) (uint32, bool) {
	picked, seen := uint32(0), 0
	for u := range s.Adj[v].All() {
		if !keep(u) {
			continue
		}

		seen++
		if s.Rand.IntN(seen) == 0 {
			picked = u
		}
	}

	return picked, seen > 0
}
