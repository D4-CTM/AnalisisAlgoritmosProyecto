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

func TestOptArg(t *testing.T) {
	var out []uint32
	args := []any{"graph", &out, nil}

	if p, err := OptArg[*[]uint32](args, 1); err != nil || p != &out {
		t.Errorf("present: got (%v, %v), want (&out, nil)", p, err)
	}
	for _, i := range []int{2, 3} { // untyped nil, missing
		if p, err := OptArg[*[]uint32](args, i); err != nil || p != nil {
			t.Errorf("index %d: got (%v, %v), want (nil, nil)", i, p, err)
		}
	}
	if _, err := OptArg[*[]int](args, 1); err == nil {
		t.Error("wrong type: expected an error")
	}

	// A solver filling its output through the pointer, as ExecuteSolver passes it along.
	solve := func(ctx context.Context, args ...any) (bool, error) {
		p, err := OptArg[*[]uint32](args, 1)
		if err != nil {
			return false, err
		}
		if p != nil {
			*p = []uint32{0, 2}
		}
		return true, nil
	}
	if ok, _, err := ExecuteSolver(context.Background(), solve, "items", &out); err != nil || !ok || len(out) != 2 {
		t.Errorf("got (%v, %v) with out=%v, want (true, nil) with out=[0 2]", ok, err, out)
	}
	if ok, _, err := ExecuteSolver(context.Background(), solve, "items"); err != nil || !ok {
		t.Errorf("without output: got (%v, %v), want (true, nil)", ok, err)
	}
}
