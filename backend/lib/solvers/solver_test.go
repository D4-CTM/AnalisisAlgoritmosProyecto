package solvers

import (
	"context"
	"testing"
)

func TestArg(t *testing.T) {
	args := []any{uint32(7), true}

	if v, err := Arg[uint32](args, 0); err != nil || v != 7 {
		t.Errorf("matching type: got (%v, %v), want (7, nil)", v, err)
	}
	if _, err := Arg[int](args, 0); err == nil {
		t.Error("wrong type: expected an error")
	}
	for _, i := range []int{-1, 2} {
		if _, err := Arg[bool](args, i); err == nil {
			t.Errorf("index %d: expected an error", i)
		}
	}
}

func TestExecuteSolverPassesArgs(t *testing.T) {
	solve := func(ctx context.Context, args ...any) (bool, error) {
		return Arg[bool](args, 1)
	}

	if ok, _, err := ExecuteSolver(context.Background(), solve, "graph", true); err != nil || !ok {
		t.Errorf("got (%v, %v), want (true, nil)", ok, err)
	}
}
