package bruteforce

import (
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"testing"
)

var typed = map[string]func(context.Context, graph.Graph) (bool, error){"v1": SolverV1, "v2": SolverV2}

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

// Tries every vertex order starting at 0. Only usable on tiny graphs.
func bruteForce(g graph.Graph) bool {
	n := g.Vertices()
	perm := make([]uint32, n)
	for i := range perm {
		perm[i] = uint32(i)
	}

	var try func(k int) bool
	try = func(k int) bool {
		if k == int(n) {
			return g.HasNeighboor(perm[n-1], perm[0])
		}
		for i := k; i < int(n); i++ {
			perm[k], perm[i] = perm[i], perm[k]
			if g.HasNeighboor(perm[k-1], perm[k]) && try(k+1) {
				return true
			}
			perm[k], perm[i] = perm[i], perm[k]
		}
		return false
	}

	return try(1)
}

func TestSolverHamiltonianGraphs(t *testing.T) {
	for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
		for _, n := range []uint32{3, 10, 20} {
			g, err := creator.Hamiltonian(n, min(n+n/2, n*(n-1)/2), kind)
			if err != nil {
				t.Fatal(err)
			}

			for name, solve := range typed {
				ok, err := solve(context.Background(), g)
				if err != nil || !ok {
					t.Errorf("%s kind=%d n=%d: got (%v, %v), want (true, nil)", name, kind, n, ok, err)
				}
			}
		}
	}
}

func TestSolverCrossesWordBoundary(t *testing.T) {
	// A plain 66-vertex cycle: rows span two uint64 words.
	const n = 66
	var edges [][2]uint32
	for i := range uint32(n) {
		edges = append(edges, [2]uint32{i, (i + 1) % n})
	}

	g := bitMapFromEdges(n, edges)
	for name, solve := range typed {
		ok, err := solve(context.Background(), g)
		if err != nil || !ok {
			t.Errorf("%s: got (%v, %v), want (true, nil)", name, ok, err)
		}
	}
}

func TestSolverPetersen(t *testing.T) {
	// 3-regular and famously non-Hamiltonian.
	edges := [][2]uint32{
		{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0}, // outer cycle
		{5, 7}, {7, 9}, {9, 6}, {6, 8}, {8, 5}, // inner star
		{0, 5}, {1, 6}, {2, 7}, {3, 8}, {4, 9}, // spokes
	}

	g := bitMapFromEdges(10, edges)
	for name, solve := range typed {
		ok, err := solve(context.Background(), g)
		if err != nil || ok {
			t.Errorf("%s: got (%v, %v), want (false, nil)", name, ok, err)
		}
	}
}

func TestSolverErrors(t *testing.T) {
	tooSmall := bitMapFromEdges(2, [][2]uint32{{0, 1}})
	single := bitMapFromEdges(1, nil)

	for version, solve := range typed {
		for name, g := range map[string]graph.Graph{"two vertices": tooSmall, "single": single} {
			if _, err := solve(context.Background(), g); err == nil {
				t.Errorf("%s %s: expected an error", version, name)
			}
		}
	}

	// v2 checks every degree before searching. v1 only fails if the search reaches the leaf.
	leaf := bitMapFromEdges(4, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {2, 3}})
	if _, err := SolverV2(context.Background(), leaf); err == nil {
		t.Error("v2 leaf: expected an error")
	}
}

func TestGetSolver(t *testing.T) {
	for _, version := range []string{"", "v1", "v2"} {
		if _, err := GetSolver(version); err != nil {
			t.Errorf("%q: %v", version, err)
		}
	}

	for _, version := range []string{"v3", "V2", "2"} {
		if _, err := GetSolver(version); err == nil {
			t.Errorf("%q: expected an error", version)
		}
	}
}

func TestSolverMatchesBruteForce(t *testing.T) {
	for range 200 {
		g, err := creator.Random(8, 12, graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}

		want := bruteForce(g)
		for name, solve := range typed {
			ok, err := solve(context.Background(), g)
			// creator.Random guarantees every vertex has >= 2 edges, so the leaf early stop never triggers.
			if err != nil {
				t.Fatalf("%s: unexpected error %v for %v", name, err, g.Data())
			}

			if ok != want {
				t.Fatalf("%s=%v brute force=%v for %v", name, ok, want, g.Data())
			}
		}
	}
}

// A cancelled context stops the search. The graph is too large to finish before the first check.
func TestSolverCancelled(t *testing.T) {
	g, err := creator.Random(60, 90, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	for name, solve := range typed {
		if _, err := solve(ctx, g); err != context.Canceled {
			t.Errorf("%s: got %v, want context.Canceled", name, err)
		}
	}
}
