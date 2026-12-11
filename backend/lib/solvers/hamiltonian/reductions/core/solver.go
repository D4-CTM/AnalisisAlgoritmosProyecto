// Package core is the reductions: the forcing rules that remove edges no Hamiltonian cycle can use, or prove that
// there is no cycle. On its own it closes a cycle only when the forced edges already form one.
package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Reduce runs the forcing rules on s until nothing changes or the answer is settled. Propagate already works to a
// fixpoint, so one call is enough.
func Reduce(ctx context.Context, s *pathcover.State) error {
	s.SetContext(ctx)
	Propagate(s)

	return ctx.Err()
}

// Solve decides g with the reductions alone. It finds a cycle only when the forced edges form one, proves there is
// none when a rule does, and otherwise gives up.
func Solve(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	s, err := pathcover.NewState(g, 0)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}

	if err := Reduce(ctx, s); err != nil {
		return pathcover.Outcome{}, err
	}
	return s.Outcome(), nil
}
