package core

import (
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"testing"
)

func TestBalancedCut(t *testing.T) {
	s := testgraphs.FreshState(t, 10, testgraphs.TwoK4s)
	a, b, sides, ok := BalancedCut(s)
	if !ok || min(a, b) != 0 || max(a, b) != 1 || len(sides[0]) != 4 || len(sides[1]) != 4 {
		t.Errorf("got cut {%d, %d} with sides %v (ok %v), want {0, 1} with two sides of 4", a, b, sides, ok)
	}
}

func TestBalancedCutNeedsTwoPerSide(t *testing.T) {
	// {0, 1} cuts 2 off from 3, 4, 5, a side of one vertex: splitting there wouldn't shrink anything.
	edges := [][2]uint32{{0, 2}, {2, 1}, {0, 3}, {0, 4}, {1, 5}, {1, 4}, {3, 4}, {4, 5}, {3, 5}}
	if _, _, sides, ok := BalancedCut(testgraphs.FreshState(t, 6, edges)); ok {
		t.Errorf("split into %v", sides)
	}
}
