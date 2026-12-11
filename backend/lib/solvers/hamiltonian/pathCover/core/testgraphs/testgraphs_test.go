package testgraphs

import (
	"backend/lib/structures/graphs/graph"
	"testing"
)

func TestValidCycle(t *testing.T) {
	g := FromEdges(t, graph.BIT_MAP, 5, HouseEdges)
	if err := ValidCycle(g, []uint32{0, 1, 2, 3, 4}); err != nil {
		t.Error(err)
	}
	for _, bad := range [][]uint32{{0, 2, 1, 3, 4}, {0, 1, 2, 3}, {0, 1, 2, 3, 3}} {
		if ValidCycle(g, bad) == nil {
			t.Errorf("ValidCycle accepted %v", bad)
		}
	}
}
