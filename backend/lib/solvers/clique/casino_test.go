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
