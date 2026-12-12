package branchingsolver

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"context"
	"errors"
	"testing"
)

func TestDispatcher(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 4, testgraphs.Complete(4))
	for _, version := range []string{"", "v1", "debug_v1", "dfs", "notree"} {
		solve, err := GetSolver(version)
		if err != nil {
			t.Fatal(err)
		}

		var out pathcover.Outcome
		ok, err := solve(context.Background(), g, &out)
		if err != nil || !ok || out.Status != pathcover.Found {
			t.Errorf("version %q: got (%v, %v, %v), want (true, nil, found)", version, ok, err, out.Status)
		}
		if err := testgraphs.ValidCycle(g, out.Cycle); err != nil {
			t.Errorf("version %q: %v", version, err)
		}

		if ok, err := solve(context.Background(), g); err != nil || !ok {
			t.Errorf("version %q without an outcome: got (%v, %v)", version, ok, err)
		}
		if ok, err := solve(context.Background(), g, nil, 0); err != nil || !ok {
			t.Errorf("version %q with 0 restarts: got (%v, %v)", version, ok, err)
		}
		if _, err := solve(context.Background(), g, nil, "many"); err == nil {
			t.Errorf("version %q: a restart count that isn't an int should fail", version)
		}
	}

	if _, err := GetSolver("v9"); err == nil {
		t.Error("an unknown version should fail")
	}
}

func TestCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	g := testgraphs.FromEdges(t, graph.LIST, 6, testgraphs.Complete(6))
	for _, version := range []string{"v1", "debug_v1", "dfs", "notree"} {
		solve, _ := GetSolver(version)
		if _, err := solve(ctx, g); !errors.Is(err, context.Canceled) {
			t.Errorf("version %q: got %v, want context.Canceled", version, err)
		}
	}
}
