// Package core is the reductions: the rules and cuts that remove edges no Hamiltonian cycle can use or prove that
// there is no cycle, and the split of a graph at a 2-vertex cut. On its own it closes a cycle only when the forced
// edges already form one.
package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Stages returns the reductions in the order they run: the cheap forcing first, then the two cut checks.
func Stages() []pathcover.NamedStage {
	return []pathcover.NamedStage{
		{Name: "propagate", Run: Propagate}, // forced edges: a vertex with 2 edges uses both
		{Name: "cutVertex", Run: CutVertex}, // a cut vertex or a disconnected graph: no cycle
		{Name: "twoCut", Run: TwoCut},       // a 2-vertex cut with 3+ sides: no cycle
	}
}

// Reduce runs the reductions on s until none of them changes anything or the answer is settled.
func Reduce(ctx context.Context, s *pathcover.State) error {
	s.SetContext(ctx)
	return pathcover.Repeat(ctx, s, Stages())
}

// Solve decides g with the reductions alone: it reduces the graph, splits it at its most balanced 2-vertex cut and
// reduces each side the same way. It finds a cycle only when the forced edges form one, proves there is none when a
// rule or a cut does, and otherwise gives up.
func Solve(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	s, err := pathcover.NewState(g, 0)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}

	if err := solve(ctx, s); err != nil {
		return pathcover.Outcome{}, err
	}
	return s.Outcome(), nil
}

// solve reduces s and, if that leaves it open, splits it; Split calls it again on each side.
func solve(ctx context.Context, s *pathcover.State) error {
	if err := Reduce(ctx, s); err != nil || s.Status != pathcover.NotFound {
		return err
	}

	_, err := Split(ctx, s, 0, solve, Reduce)
	return err
}
