package coreswap

import (
	"backend/lib/solvers"
	"backend/lib/structures/graphs/graph"
	"context"
	"testing"
)

func TestDebugV1DispatcherAndAnswers(t *testing.T) {
	solve, err := GetSolver("debug_v1")
	if err != nil {
		t.Fatalf("GetSolver(debug_v1): %v", err)
	}

	g := completeGraph(5, graph.BIT_MAP)
	var picked []uint32
	ok, _, err := solvers.ExecuteSolver(context.Background(), solve, g, uint32(5), &picked)
	if err != nil || !ok {
		t.Fatalf("debug_v1 on K_5: got (%v, %v), want (true, nil)", ok, err)
	}
	verifyClique(t, g, picked, 5)
}

func TestDebugV1StatsCapturePhases(t *testing.T) {
	prevEnv := statsEnv
	statsEnv = true
	defer func() {
		statsEnv = prevEnv
		statsOn = false
	}()

	// Case 1: rejected in Phase 1 (k-core).
	sparse := bitMapFromEdges(4, [][2]uint32{{0, 1}, {1, 2}, {2, 3}})
	ok, err := DebugV1(context.Background(), sparse, 3, nil)
	if err != nil || ok {
		t.Fatalf("sparse k=3: got (%v, %v), want (false, nil)", ok, err)
	}
	if stats.Phase != "kcore" || stats.CoreAlive != 0 || stats.Found {
		t.Errorf("unexpected kcore stats: %+v", stats)
	}

	// Case 2: solved in Phase 2 (greedy).
	k4 := completeGraph(4, graph.BIT_MAP)
	ok, err = DebugV1(context.Background(), k4, 4, nil)
	if err != nil || !ok {
		t.Fatalf("K_4 k=4: got (%v, %v), want (true, nil)", ok, err)
	}
	if stats.Phase != "greedy" || stats.BestGreedy != 4 || stats.SeedsTried == 0 || !stats.Found {
		t.Errorf("unexpected greedy stats: %+v", stats)
	}
}
