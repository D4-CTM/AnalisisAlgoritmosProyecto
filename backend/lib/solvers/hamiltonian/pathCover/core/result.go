package core

import (
	"backend/lib/solvers"
	"backend/lib/structures/graphs/graph"
	"context"
)

// Status is the three-valued answer of the solver.
type Status uint8

const (
	// NotFound means the search gave up: a cycle may or may not exist.
	NotFound Status = iota
	// Found means Outcome.Cycle holds a Hamiltonian cycle.
	Found
	// ProvenNone means a reduction proved that no Hamiltonian cycle exists.
	ProvenNone
)

// String returns the name the benchmark CSV uses for s.
func (s Status) String() string {
	switch s {
	case Found:
		return "found"
	case ProvenNone:
		return "provenNone"
	default:
		return "notFound"
	}
}

// Outcome is what the solver hands back: its answer and, when Found, the cycle in the graph's own labels.
type Outcome struct {
	Status Status
	Cycle  []uint32
}

// WithOutcome wraps a solver that returns an Outcome into a solvers.SolverFunc taking the graph.Graph and, optionally,
// an *Outcome that receives the answer and the cycle. The bool is true only for Found. It is GraphOnly for solvers
// with a three-valued answer.
func WithOutcome(solve func(context.Context, graph.Graph) (Outcome, error)) solvers.SolverFunc {
	return func(ctx context.Context, args ...any) (bool, error) {
		g, err := solvers.Arg[graph.Graph](args, 0)
		if err != nil {
			return false, err
		}
		out, err := solvers.OptArg[*Outcome](args, 1)
		if err != nil {
			return false, err
		}

		result, err := solve(ctx, g)
		if err != nil {
			return false, err
		}
		if out != nil {
			*out = result
		}

		return result.Status == Found, nil
	}
}

// WithRestarts is WithOutcome for a solver that starts over from new roots: after the graph.Graph and the *Outcome, it
// takes an optional int, how many restarts the solver may make. Missing, it is `restarts`; a nil *Outcome may be passed
// to give only the count.
//
// Function created by claude
func WithRestarts(solve func(context.Context, graph.Graph, int) (Outcome, error), restarts int) solvers.SolverFunc {
	return func(ctx context.Context, args ...any) (bool, error) {
		if len(args) > 2 {
			n, err := solvers.Arg[int](args, 2)
			if err != nil {
				return false, err
			}
			restarts, args = n, args[:2]
		}

		return WithOutcome(func(ctx context.Context, g graph.Graph) (Outcome, error) {
			return solve(ctx, g, restarts)
		})(ctx, args...)
	}
}
