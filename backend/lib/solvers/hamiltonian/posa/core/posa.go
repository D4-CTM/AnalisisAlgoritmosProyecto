// Package core is Pósa's rotation-extension with random choices, the community baseline the branching solver is
// compared against. It works on pathCover's State, with a single path and no pieces.
package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// STEP_FACTOR bounds a run at STEP_FACTOR·n² steps, so a graph it can't close ends as pathcover.NotFound instead of running
// until the timeout.
const STEP_FACTOR = 10

// Solve is Pósa's rotation-extension with random choices, the community baseline. It starts at a random vertex; then,
// until the line closes or STEP_FACTOR·n² steps pass, it extends the tail when it can and rotates it otherwise. It
// never proves that no cycle exists.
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

		if !Extend(s) {
			Rotate(s)
		}
	}

	return s.Outcome(), nil
}

// Extend appends one of the tail's neighbours off the line, chosen at random, as the new tail. It reports false when
// every neighbour of the tail is on the line.
func Extend(s *pathcover.State) bool {
	u, ok := randomNeighbour(s, s.Line[len(s.Line)-1], func(u uint32) bool { return s.PieceOf[u] != pathcover.NoIndex })
	if !ok {
		return false
	}

	s.AppendLine(s.CutStretch(s.PieceOf[u], 0, 0))
	return true
}

// Rotate makes one Pósa rotation at the tail on a random pivot: the tail touches the line vertex Line[i], so reversing
// Line[i+1..last] keeps every vertex on the line and makes Line[i+1] the new tail. A tail with every neighbour on the
// line and degree 2 or more always has a pivot before its predecessor.
func Rotate(s *pathcover.State) {
	last := len(s.Line) - 1
	u, _ := randomNeighbour(s, s.Line[last], func(u uint32) bool { return s.PieceOf[u] == pathcover.NoIndex && int(s.Pos[u]) < last-1 })
	s.ReverseLine(int(s.Pos[u])+1, last)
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
