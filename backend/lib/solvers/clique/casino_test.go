package clique_test

import (
	"backend/lib/solvers/clique"
	bk "backend/lib/solvers/clique/bronKerbosch"
	cs "backend/lib/solvers/clique/coreSwap"
	"context"
	"slices"
	"testing"
)

func TestCasinoScenarioSyndicateDetected(t *testing.T) {
	g, players, _ := clique.CasinoScenario()
	if g.Vertices() != uint32(len(players)) {
		t.Fatalf("vertices=%d != players=%d", g.Vertices(), len(players))
	}

	var bkOut, csOut []uint32
	bkOk, err := bk.SolverV2(context.Background(), g, 5, &bkOut)
	if err != nil || !bkOk {
		t.Fatalf("bronKerbosch v2 on casino scenario: got (%v, %v), want (true, nil)", bkOk, err)
	}

	csOk, err := cs.SolverV1(context.Background(), g, 5, &csOut)
	if err != nil || !csOk {
		t.Fatalf("coreSwap v1 on casino scenario: got (%v, %v), want (true, nil)", csOk, err)
	}

	slices.Sort(bkOut)
	slices.Sort(csOut)
	want := []uint32{2, 5, 8, 11, 14}
	if !slices.Equal(bkOut, want) {
		t.Fatalf("bronKerbosch syndicate = %v, want %v", bkOut, want)
	}
	if !slices.Equal(csOut, want) {
		t.Fatalf("coreSwap syndicate = %v, want %v", csOut, want)
	}

	// No 6-player syndicate exists in the VIP room.
	if ok, err := bk.SolverV2(context.Background(), g, 6, nil); err != nil || ok {
		t.Fatalf("k=6 on casino scenario: got (%v, %v), want (false, nil)", ok, err)
	}
}

func TestGetCasinoScenarioVariants(t *testing.T) {
	// Default empty key resolves to "vip".
	defSpec, err := clique.GetCasinoScenario("")
	if err != nil {
		t.Fatalf("default scenario error: %v", err)
	}
	if defSpec.Key != "vip" || defSpec.K != 5 || len(defSpec.Players) != 18 {
		t.Fatalf("unexpected default scenario: key=%q k=%d players=%d", defSpec.Key, defSpec.K, len(defSpec.Players))
	}

	// Trap scenario: must enter Phase 3 repair, execute >= 1 swap, and find {0, 1, 2, 3}.
	trapSpec, err := clique.GetCasinoScenario("trap")
	if err != nil {
		t.Fatalf("trap scenario error: %v", err)
	}
	if trapSpec.K != 4 || len(trapSpec.Players) != 16 {
		t.Fatalf("unexpected trap spec: k=%d players=%d", trapSpec.K, len(trapSpec.Players))
	}

	trapTrace, err := cs.TraceV1(context.Background(), trapSpec.Graph, trapSpec.K)
	if err != nil {
		t.Fatalf("trap TraceV1 error: %v", err)
	}
	if !trapTrace.Found || trapTrace.Phase != "repair" || len(trapTrace.RepairSteps) == 0 {
		t.Fatalf("trap expected Phase 3 repair success with >=1 swap, got found=%v phase=%q swaps=%d",
			trapTrace.Found, trapTrace.Phase, len(trapTrace.RepairSteps))
	}
	sortedTrap := slices.Clone(trapTrace.Clique)
	slices.Sort(sortedTrap)
	wantTrap := []uint32{0, 1, 2, 3}
	if !slices.Equal(sortedTrap, wantTrap) {
		t.Fatalf("trap clique = %v, want %v", sortedTrap, wantTrap)
	}

	var bkTrap []uint32
	if ok, err := bk.SolverV2(context.Background(), trapSpec.Graph, trapSpec.K, &bkTrap); err != nil || !ok {
		t.Fatalf("bk v2 on trap: got (%v, %v), want (true, nil)", ok, err)
	}

	// Clean scenario: K_{5,5} survives 2-core completely and is certified clean by 2-coloring (< 3).
	cleanSpec, err := clique.GetCasinoScenario("clean")
	if err != nil {
		t.Fatalf("clean scenario error: %v", err)
	}
	if cleanSpec.K != 3 || len(cleanSpec.Players) != 10 {
		t.Fatalf("unexpected clean spec: k=%d players=%d", cleanSpec.K, len(cleanSpec.Players))
	}

	cleanTrace, err := cs.TraceV1(context.Background(), cleanSpec.Graph, cleanSpec.K)
	if err != nil {
		t.Fatalf("clean TraceV1 error: %v", err)
	}
	if cleanTrace.Found || cleanTrace.Phase != "coloring" || len(cleanTrace.CoreAlive) != 10 || len(cleanTrace.CorePruned) != 0 || cleanTrace.ColorsUsed != 2 {
		t.Fatalf("clean trace mismatch: found=%v phase=%q alive=%d pruned=%d colors=%d",
			cleanTrace.Found, cleanTrace.Phase, len(cleanTrace.CoreAlive), len(cleanTrace.CorePruned), cleanTrace.ColorsUsed)
	}
	if ok, err := bk.SolverV2(context.Background(), cleanSpec.Graph, cleanSpec.K, nil); err != nil || ok {
		t.Fatalf("bk v2 on clean: got (%v, %v), want (false, nil)", ok, err)
	}

	// Unknown scenario returns an error.
	if _, err := clique.GetCasinoScenario("nonexistent"); err == nil {
		t.Fatalf("expected error for unknown scenario")
	}
}
