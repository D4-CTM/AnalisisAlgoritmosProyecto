package heldkarp

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"testing"
)

// Builds an unweighted BitMapGraph from an edge list.
func bitMapFromEdges(verts uint32, edges [][2]uint32) *graph.BitMapGraph {
	w := (verts + 63) / 64
	data := make([]uint64, verts*w)
	for _, e := range edges {
		a, b := e[0], e[1]
		data[a*w+b/64] |= 1 << (b % 64)
		data[b*w+a/64] |= 1 << (a % 64)
	}

	return &graph.BitMapGraph{VertCount: verts, EdgeCount: uint32(len(edges)), BitMap: data}
}

func TestSolverHamiltonianGraphs(t *testing.T) {
	for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
		for _, n := range []uint32{3, 10, 20} {
			g, err := creator.Hamiltonian(n, min(n+n/2, n*(n-1)/2), kind)
			if err != nil {
				t.Fatal(err)
			}

			if ok, err := SolverV1(context.Background(), g); err != nil || !ok {
				t.Errorf("kind=%d n=%d: got (%v, %v), want (true, nil)", kind, n, ok, err)
			}
		}
	}
}

func TestSolverPetersen(t *testing.T) {
	// 3-regular and famously non-Hamiltonian.
	edges := [][2]uint32{
		{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0},
		{5, 7}, {7, 9}, {9, 6}, {6, 8}, {8, 5},
		{0, 5}, {1, 6}, {2, 7}, {3, 8}, {4, 9},
	}

	if ok, err := SolverV1(context.Background(), bitMapFromEdges(10, edges)); err != nil || ok {
		t.Errorf("got (%v, %v), want (false, nil)", ok, err)
	}
}

func TestSolverErrors(t *testing.T) {
	for name, g := range map[string]graph.Graph{
		"single":       bitMapFromEdges(1, nil),
		"two vertices": bitMapFromEdges(2, [][2]uint32{{0, 1}}),
		"too large":    bitMapFromEdges(MAX_VERTICES+1, nil),
	} {
		if _, err := SolverV1(context.Background(), g); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestGetSolver(t *testing.T) {
	for _, version := range []string{"", "v1"} {
		if _, err := GetSolver(version); err != nil {
			t.Errorf("%q: %v", version, err)
		}
	}

	for _, version := range []string{"v2", "V1", "1"} {
		if _, err := GetSolver(version); err == nil {
			t.Errorf("%q: expected an error", version)
		}
	}
}

func TestSolverMatchesBruteForce(t *testing.T) {
	for _, size := range [][2]uint32{{8, 12}, {12, 18}, {16, 24}} {
		for range 100 {
			g, err := creator.Random(size[0], size[1], graph.BIT_MAP)
			if err != nil {
				t.Fatal(err)
			}

			want, err := bruteforce.SolverV2(context.Background(), g)
			if err != nil {
				t.Fatal(err)
			}

			if ok, err := SolverV1(context.Background(), g); err != nil || ok != want {
				t.Fatalf("held-karp=(%v, %v) brute force=%v for %v", ok, err, want, g.Data())
			}
		}
	}
}

// A cancelled context stops the table fill. 25 vertices means 2^24 masks, past the first check.
func TestSolverCancelled(t *testing.T) {
	g, err := creator.Random(25, 40, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := SolverV1(ctx, g); err != context.Canceled {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
