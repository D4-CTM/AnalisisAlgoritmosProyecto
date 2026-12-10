package coreswap

import (
	"context"
	"testing"
)

// Tests that repairClique escapes a maximal (k-1)-clique decoy via 1-swap and finds the real k-clique.
// Graph: {0, 1, 2, 3} is a K_4 (real 4-clique), while {0, 1, 4} is a maximal 3-clique decoy
// (4 is adjacent to 0 and 1, but NOT to 2 or 3). Starting repair from {0, 1, 4} must swap out 4
// for 2 (or 3) and then extend with the remaining vertex to reach size 4.
func TestRepairCliqueEscapesDecoy(t *testing.T) {
	edges := [][2]uint32{
		// Real K_4 on {0, 1, 2, 3}
		{0, 1}, {0, 2}, {0, 3},
		{1, 2}, {1, 3},
		{2, 3},
		// Decoy vertex 4 connected to {0, 1} and an extra vertex 5 to stay in 3-core
		{0, 4}, {1, 4}, {4, 5}, {0, 5}, {1, 5},
	}

	g := bitMapFromEdges(6, edges)
	words := uint32(1)
	alive, coreDeg, aliveCount := peelKCore(g.BitMap, 6, words, 3)
	if aliveCount < 4 {
		t.Fatalf("expected at least 4 vertices in 3-core, got %d", aliveCount)
	}

	decoy := []uint32{0, 1, 4}
	repaired, ok, err := repairClique(context.Background(), g.BitMap, alive, coreDeg, 6, words, 4, decoy)
	if err != nil || !ok {
		t.Fatalf("repairClique from decoy: got (%v, %v), want (true, nil)", ok, err)
	}
	verifyClique(t, g, repaired, 4)
}

func TestRepairCliqueImpossibleReturnsFalse(t *testing.T) {
	// K_4 minus one edge (2, 3): max clique is 3, searching for k=4 must fail cleanly.
	g := bitMapFromEdges(4, [][2]uint32{
		{0, 1}, {0, 2}, {0, 3},
		{1, 2}, {1, 3},
	})
	words := uint32(1)
	alive := []uint64{0b1111}
	coreDeg := []uint32{3, 3, 2, 2}

	_, ok, err := repairClique(context.Background(), g.BitMap, alive, coreDeg, 4, words, 4, []uint32{0, 1, 2})
	if err != nil || ok {
		t.Fatalf("got (%v, %v), want (false, nil)", ok, err)
	}
}

func TestRepairCliqueCancelled(t *testing.T) {
	g := bitMapFromEdges(4, [][2]uint32{
		{0, 1}, {0, 2}, {0, 3},
		{1, 2}, {1, 3}, {2, 3},
	})
	alive := []uint64{0b1111}
	coreDeg := []uint32{3, 3, 3, 3}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, _, err := repairClique(ctx, g.BitMap, alive, coreDeg, 4, 1, 4, []uint32{0, 1}); err != context.Canceled {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
