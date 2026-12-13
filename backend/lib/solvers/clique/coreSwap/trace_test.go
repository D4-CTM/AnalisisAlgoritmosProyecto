package coreswap

import (
	"backend/lib/solvers/clique"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"math/rand/v2"
	"slices"
	"testing"
)

func assertTraceMatchesSolver(t *testing.T, label string, g graph.Graph, k uint32) TraceResult {
	t.Helper()

	var solverClique []uint32
	ok, err := SolverV1(context.Background(), g, k, &solverClique)
	if err != nil {
		t.Fatalf("%s: SolverV1 error: %v", label, err)
	}

	trace, err := TraceV1(context.Background(), g, k)
	if err != nil {
		t.Fatalf("%s: TraceV1 error: %v", label, err)
	}

	if trace.Found != ok {
		t.Fatalf("%s: TraceV1.Found = %v, SolverV1 = %v (phase=%s)", label, trace.Found, ok, trace.Phase)
	}

	if trace.Vertices != g.Vertices() || trace.Edges != g.Edges() || trace.K != k {
		t.Fatalf("%s: metadata mismatch: got (V=%d,E=%d,K=%d) want (V=%d,E=%d,K=%d)",
			label, trace.Vertices, trace.Edges, trace.K, g.Vertices(), g.Edges(), k)
	}

	if ok {
		verifyClique(t, g, trace.Clique, k)
		if !slices.Equal(trace.Clique, solverClique) {
			t.Fatalf("%s: TraceV1.Clique = %v, SolverV1 = %v", label, trace.Clique, solverClique)
		}
	} else if len(trace.Clique) != 0 {
		t.Fatalf("%s: expected empty Clique when Found=false, got %v", label, trace.Clique)
	}

	return trace
}

func TestTraceMatchesSolverKnownGraphs(t *testing.T) {
	// Complete graph K_6 across all k=1..7
	k6 := completeGraph(6, graph.BIT_MAP)
	for k := uint32(1); k <= 7; k++ {
		tr := assertTraceMatchesSolver(t, "K6", k6, k)
		if k == 1 && tr.Phase != "trivial" {
			t.Fatalf("K6 k=1: phase = %q, want trivial", tr.Phase)
		}
		if k == 7 && tr.Phase != "trivial" {
			t.Fatalf("K6 k=7: phase = %q, want trivial", tr.Phase)
		}
	}

	// Bipartite K_{4,4}: survives 2-core, rejected by 2-coloring for k=3
	var k44Edges [][2]uint32
	for a := uint32(0); a < 4; a++ {
		for b := uint32(4); b < 8; b++ {
			k44Edges = append(k44Edges, [2]uint32{a, b})
		}
	}
	k44 := bitMapFromEdges(8, k44Edges)
	trK44 := assertTraceMatchesSolver(t, "K4,4 k=3", k44, 3)
	if trK44.Phase != "coloring" || trK44.ColorsUsed != 2 || trK44.Found {
		t.Fatalf("K4,4 k=3: got phase=%q colors=%d found=%v, want coloring/2/false",
			trK44.Phase, trK44.ColorsUsed, trK44.Found)
	}
	assertTraceMatchesSolver(t, "K4,4 k=2", k44, 2)

	// Petersen graph
	petersen := bitMapFromEdges(10, [][2]uint32{
		{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0},
		{5, 7}, {7, 9}, {9, 6}, {6, 8}, {8, 5},
		{0, 5}, {1, 6}, {2, 7}, {3, 8}, {4, 9},
	})
	assertTraceMatchesSolver(t, "Petersen k=2", petersen, 2)
	assertTraceMatchesSolver(t, "Petersen k=3", petersen, 3)
	trPet4 := assertTraceMatchesSolver(t, "Petersen k=4", petersen, 4)
	if trPet4.Phase != "coloring" || trPet4.Found {
		t.Fatalf("Petersen k=4: got phase=%q found=%v, want coloring/false", trPet4.Phase, trPet4.Found)
	}
	trPet5 := assertTraceMatchesSolver(t, "Petersen k=5", petersen, 5)
	if trPet5.Phase != "kcore" || trPet5.Found {
		t.Fatalf("Petersen k=5: got phase=%q found=%v, want kcore/false", trPet5.Phase, trPet5.Found)
	}
}

func TestTraceMatchesSolverRandomGraphs(t *testing.T) {
	configs := [][3]uint32{
		{12, 30, 4},
		{16, 65, 4},
		{20, 105, 5},
		{24, 150, 5},
	}

	for _, cfg := range configs {
		verts, edges, k := cfg[0], cfg[1], cfg[2]
		for seed := uint64(1); seed <= 25; seed++ {
			rng := rand.New(rand.NewPCG(seed, seed+900))
			g, err := creator.RandomWith(rng, verts, edges, graph.BIT_MAP)
			if err != nil {
				t.Fatal(err)
			}
			assertTraceMatchesSolver(t, "random", g, k)
		}
	}
}

func TestTraceMatchesSolverCasinoScenarios(t *testing.T) {
	for _, key := range []string{"vip", "trap", "clean"} {
		spec, err := clique.GetCasinoScenario(key)
		if err != nil {
			t.Fatalf("scenario %q: %v", key, err)
		}
		tr := assertTraceMatchesSolver(t, "casino-"+key, spec.Graph, spec.K)
		switch key {
		case "vip":
			if !tr.Found || len(tr.CorePruned) == 0 || len(tr.GreedySteps) == 0 {
				t.Fatalf("vip trace unexpected: found=%v pruned=%d greedy=%d",
					tr.Found, len(tr.CorePruned), len(tr.GreedySteps))
			}
		case "trap":
			if !tr.Found || tr.Phase != "repair" || len(tr.RepairSteps) == 0 {
				t.Fatalf("trap trace unexpected: found=%v phase=%q repairSteps=%d",
					tr.Found, tr.Phase, len(tr.RepairSteps))
			}
		case "clean":
			if tr.Found || tr.Phase != "coloring" || tr.ColorsUsed != 2 {
				t.Fatalf("clean trace unexpected: found=%v phase=%q colors=%d",
					tr.Found, tr.Phase, tr.ColorsUsed)
			}
		}
	}
}

func TestTraceErrorsAndCancelled(t *testing.T) {
	valid := bitMapFromEdges(3, [][2]uint32{{0, 1}, {1, 2}})
	if _, err := TraceV1(context.Background(), nil, 2); err == nil {
		t.Errorf("nil graph: expected error")
	}
	if _, err := TraceV1(context.Background(), valid, 0); err == nil {
		t.Errorf("k=0: expected error")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := TraceV1(ctx, valid, 2); err != context.Canceled {
		t.Errorf("cancelled ctx: got %v, want context.Canceled", err)
	}
}
