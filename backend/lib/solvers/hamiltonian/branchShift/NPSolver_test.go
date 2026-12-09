package branchshift

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/dfs"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkPath fails unless `path` runs from `from` to `to` (anywhere with ANY_END) through every vertex of `verts` once,
// along edges of `g`.
func checkPath(t *testing.T, g graph.Graph, path []uint32, from, to uint32, verts []uint32) {
	t.Helper()
	if len(path) != len(verts) || path[0] != from || (to != ANY_END && path[len(path)-1] != to) {
		t.Fatalf("path %v doesn't run %d → %d through %v", path, from, to, verts)
	}
	for i, v := range path {
		if !slices.Contains(verts, v) || slices.Contains(path[:i], v) {
			t.Fatalf("path %v holds %d outside the window or twice", path, v)
		}
		if i > 0 && !g.HasNeighboor(path[i-1], v) {
			t.Fatalf("path %v uses %d-%d, which isn't an edge", path, path[i-1], v)
		}
	}
}

// Square 0-1-2-3-0 with a tail 2-4-5-2.
func TestHamiltonianPath(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 0}, {2, 4}, {4, 5}, {5, 2}}
	tests := []struct {
		name     string
		from, to uint32
		verts    []uint32
		found    bool
	}{
		{"whole square", 0, 1, []uint32{0, 1, 2, 3}, true},
		{"edge outside the window doesn't count", 1, 3, []uint32{1, 3}, false},
		{"through a vertex off the direct way", 1, 3, []uint32{1, 0, 3}, true},
		{"the end can't come early", 0, 3, []uint32{0, 1, 2, 3}, true},
		{"no way through every vertex", 0, 2, []uint32{0, 1, 2, 3, 4, 5}, false},
		{"any end", 1, ANY_END, []uint32{0, 1, 2, 3, 4, 5}, true},                      // 1 0 3 2 4 5
		{"any end, 1 and 3 only meet through 0", 0, ANY_END, []uint32{0, 1, 3}, false}, // 0 can't sit in the middle
		{"single vertex", 3, 3, []uint32{3}, true},
	}

	for _, tc := range tests {
		for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
			g := build(t, kind, 6, edges)
			d, err := dfs.RunDfs(g, 0, -1)
			if err != nil {
				t.Fatal(err)
			}

			path, err := hamiltonianPath(context.Background(), d.Adj, tc.from, tc.to, tc.verts)
			if err != nil {
				t.Fatal(err)
			}
			if (path != nil) != tc.found {
				t.Errorf("%s kind %d: got %v, want found %v", tc.name, kind, path, tc.found)
				continue
			}
			if path != nil {
				checkPath(t, g, path, tc.from, tc.to, tc.verts)
			}
		}
	}
}

func TestHamiltonianPathErrors(t *testing.T) {
	d, err := dfs.RunDfs(build(t, graph.BIT_MAP, 4, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 0}}), 0, -1)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		from, to uint32
		verts    []uint32
	}{
		{"repeat", 0, 2, []uint32{0, 1, 1, 2}},
		{"start missing", 3, 2, []uint32{0, 1, 2}},
		{"end missing", 0, 3, []uint32{0, 1, 2}},
	}

	for _, tc := range tests {
		if _, err := hamiltonianPath(context.Background(), d.Adj, tc.from, tc.to, tc.verts); err == nil {
			t.Errorf("%s: want an error", tc.name)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := hamiltonianPath(ctx, d.Adj, 0, 3, []uint32{0, 1, 2, 3}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: got %v, want context.Canceled", err)
	}
}

// A graph has a Hamiltonian cycle exactly when some neighbour b of 0 ends a Hamiltonian path from 0.
func TestHamiltonianPathAgainstBruteForce(t *testing.T) {
	for i := range 1000 {
		n := uint32(4 + i%9)
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(n))), n*(n-1)/2), graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}
		want, err := bruteforce.SolverV2(context.Background(), g)
		if err != nil {
			continue // a vertex with 1 edge or fewer
		}
		d, err := dfs.RunDfs(g, 0, -1)
		if err != nil {
			t.Fatal(err)
		}

		got := false
		for _, b := range d.Adj[0] {
			path, err := hamiltonianPath(context.Background(), d.Adj, 0, b, d.Order)
			if err != nil {
				t.Fatal(err)
			}
			if path != nil {
				checkPath(t, g, path, 0, b, d.Order)
				got = true
			}
		}
		if got != want && uint32(len(d.Order)) == n {
			t.Fatalf("graph %d (n = %d): path 0 → neighbour %v, brute force cycle %v", i, n, got, want)
		}
	}
}
