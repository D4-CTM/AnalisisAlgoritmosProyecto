package creator

import (
	bk "backend/lib/solvers/clique/bronKerbosch"
	"backend/lib/structures/graphs/graph"
	"context"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestCliqueAllKinds(t *testing.T) {
	for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
		g, err := Clique(12, 20, 5, kind)
		if err != nil {
			t.Fatalf("kind=%d: %v", kind, err)
		}
		if g.Vertices() != 12 || g.Edges() != 20 {
			t.Fatalf("kind=%d: got (%d, %d), want (12, 20)", kind, g.Vertices(), g.Edges())
		}

		ok, err := bk.SolverV2(context.Background(), g, 5, nil)
		if err != nil || !ok {
			t.Fatalf("kind=%d: expected planted 5-clique, got (%v, %v)", kind, ok, err)
		}
	}
}

func TestCliqueWithDeterministic(t *testing.T) {
	g1, err := CliqueWith(rand.New(rand.NewPCG(7, 7)), 15, 30, 5, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}
	g2, err := CliqueWith(rand.New(rand.NewPCG(7, 7)), 15, 30, 5, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(g1.Data().([]uint64), g2.Data().([]uint64)) {
		t.Fatalf("same seed produced different bitmaps")
	}
}

func TestCliqueErrors(t *testing.T) {
	if _, err := Clique(5, 5, 0, graph.BIT_MAP); err == nil {
		t.Errorf("k=0: expected an error")
	}
	if _, err := Clique(5, 10, 6, graph.BIT_MAP); err == nil {
		t.Errorf("k > vertices: expected an error")
	}
	if _, err := Clique(6, 9, 5, graph.BIT_MAP); err == nil {
		t.Errorf("edges < k*(k-1)/2: expected an error")
	}
	if _, err := Clique(5, 11, 3, graph.BIT_MAP); err == nil {
		t.Errorf("edges > maxEdges: expected an error")
	}
}
