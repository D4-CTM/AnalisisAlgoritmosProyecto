// Package solvers holds what every NP problem solver shares: one func shape, so dispatchers can hand any solver to
// the same timing and benchmarking code.
package solvers

import (
	"context"
	"fmt"
	"reflect"
	"time"
)

// Answers a decision problem. `ctx` stops the search early: once it is done the solver returns ctx.Err().
// `args` are solver specific; each dispatcher documents and unpacks its own (see Arg).
type SolverFunc func(ctx context.Context, args ...any) (bool, error)

// Runs `solve` and reports how long the whole call took.
func ExecuteSolver(ctx context.Context, solve SolverFunc, args ...any) (bool, time.Duration, error) {
	now := time.Now()
	ok, err := solve(ctx, args...)
	return ok, time.Since(now), err
}

// Returns args[i] as T. Fails when it is missing or holds another type.
func Arg[T any](args []any, i int) (T, error) {
	var zero T
	if i < 0 || i >= len(args) {
		return zero, fmt.Errorf("Missing solver argument #%d. Received %d arguments", i, len(args))
	}

	v, ok := args[i].(T)
	if !ok {
		return zero, fmt.Errorf("Solver argument #%d is %T, expected %v", i, args[i], reflect.TypeFor[T]())
	}

	return v, nil
}

// Like Arg, but a missing or untyped nil args[i] returns T's zero value instead of failing. Meant for optional
// arguments, such as an output pointer the caller may leave out (see AGENTS.md, "Returning more than a bool").
// Still fails when args[i] holds another type.
func OptArg[T any](args []any, i int) (T, error) {
	if i < 0 || i >= len(args) || args[i] == nil {
		var zero T
		return zero, nil
	}

	return Arg[T](args, i)
}
