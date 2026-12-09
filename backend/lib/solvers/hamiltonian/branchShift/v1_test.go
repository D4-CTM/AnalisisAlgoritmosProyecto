package branchshift

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"os"
	"testing"
)

func build(t *testing.T, kind graph.GraphType, verts uint32, edges [][2]uint32) graph.Graph {
	t.Helper()
	g, err := graph.NewEmpty(verts, kind)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edges {
		if !g.AddEdge(e[0], e[1], 1) {
			t.Fatalf("edge %v rejected", e)
		}
	}
	return g
}

// relabel returns `g` as a bitmap with its vertices shuffled, so the planted cycle 0 → 1 → … isn't the DFS order.
func relabel(t *testing.T, g graph.Graph) graph.Graph {
	t.Helper()
	n := g.Vertices()
	perm := rand.Perm(int(n))
	edges := [][2]uint32{}
	for v := range n {
		ns, _, err := g.UnweightedNeighboors(v, -1)
		if err != nil {
			t.Fatal(err)
		}
		for x := range ns {
			if v < x {
				edges = append(edges, [2]uint32{uint32(perm[v]), uint32(perm[x])})
			}
		}
	}
	return build(t, graph.BIT_MAP, n, edges)
}

// Every version, by name, for the tests that run on all of them
var allVersions = []struct {
	name  string
	solve func(context.Context, graph.Graph) (bool, error)
}{{"V1", V1}, {"V2", V2}, {"V3", V3}, {"V4", V4}, {"V5", V5}, {"V6", V6}, {"V8", V8}}

func TestV1KnownGraphs(t *testing.T) {
	petersen := [][2]uint32{
		{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0},
		{0, 5}, {1, 6}, {2, 7}, {3, 8}, {4, 9},
		{5, 7}, {7, 9}, {9, 6}, {6, 8}, {8, 5},
	}
	tests := []struct {
		name  string
		verts uint32
		edges [][2]uint32
		want  bool
	}{
		{"cycle", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 0}}, true},
		{"k4", 4, [][2]uint32{{0, 1}, {0, 2}, {0, 3}, {1, 2}, {1, 3}, {2, 3}}, true},
		{"two triangles joined by an edge", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}, {2, 3}}, false},
		{"bowtie", 5, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {2, 3}, {3, 4}, {4, 2}}, false},
		{"two triangles apart", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}}, false},
		{"petersen", 10, petersen, false},
	}

	for _, v := range allVersions {
		for _, tc := range tests {
			for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
				got, err := v.solve(context.Background(), build(t, kind, tc.verts, tc.edges))
				if err != nil {
					t.Fatal(err)
				}
				if got != tc.want {
					t.Errorf("%s %s kind %d: got %v, want %v", v.name, tc.name, kind, got, tc.want)
				}
			}
		}
	}
}

// V1 and V2 are heuristics: they may miss a cycle, but must never report one brute force doesn't find.
// V2 only adds to V1's walk, so it finds every cycle V1 finds.
func TestV1NeverClaimsAMissingCycle(t *testing.T) {
	found, foundV2, foundV3, foundV4, foundV5, foundV6, foundV8, hamiltonian := 0, 0, 0, 0, 0, 0, 0, 0

	for i := range 3000 {
		n := uint32(5 + i%16)
		edges := min(n+uint32(rand.IntN(int(n))), n*(n-1)/2)

		g, err := creator.Hamiltonian(n, edges, graph.BIT_MAP)
		if i%2 == 1 {
			g, err = creator.Random(n, edges, graph.BIT_MAP)
		}
		if err != nil {
			t.Fatal(err)
		}
		g = relabel(t, g)

		got, err := V1(context.Background(), g)
		if err != nil {
			continue // a vertex with 1 edge or fewer
		}
		want, err := bruteforce.SolverV2(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}

		gotV2, err := V2(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}

		gotV3, err := V3(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		if gotV3 && !want {
			t.Fatalf("graph %d (n = %d): V3 found a cycle brute force says doesn't exist", i, n)
		}
		gotV4, err := V4(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		if gotV4 && !want {
			t.Fatalf("graph %d (n = %d): V4 found a cycle brute force says doesn't exist", i, n)
		}
		gotV5, err := V5(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		if gotV5 && !want {
			t.Fatalf("graph %d (n = %d): V5 found a cycle brute force says doesn't exist", i, n)
		}
		gotV6, err := V6(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		if gotV6 && !want {
			t.Fatalf("graph %d (n = %d): V6 found a cycle brute force says doesn't exist", i, n)
		}
		gotV8, err := V8(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		if gotV8 && !want {
			t.Fatalf("graph %d (n = %d): V8 found a cycle brute force says doesn't exist", i, n)
		}

		if got && !want {
			t.Fatalf("graph %d (n = %d): V1 found a cycle brute force says doesn't exist", i, n)
		}
		if gotV2 && !want {
			t.Fatalf("graph %d (n = %d): V2 found a cycle brute force says doesn't exist", i, n)
		}
		if got && !gotV2 {
			t.Fatalf("graph %d (n = %d): V1 found a cycle V2 missed", i, n)
		}
		if want {
			hamiltonian++
			if got {
				found++
			}
			if gotV2 {
				foundV2++
			}
			if gotV3 {
				foundV3++
			}
			if gotV4 {
				foundV4++
			}
			if gotV5 {
				foundV5++
			}
			if gotV6 {
				foundV6++
			}
			if gotV8 {
				foundV8++
			}
		}
	}

	t.Logf("of %d Hamiltonian graphs, V1 found %d, V2 %d, V3 %d, V4 %d, V5 %d, V6 %d and V8 %d", hamiltonian, found, foundV2, foundV3, foundV4, foundV5, foundV6, foundV8)
}

func TestV1Cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	g := build(t, graph.BIT_MAP, 4, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 0}})
	for _, v := range allVersions {
		if _, err := v.solve(ctx, g); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: got %v, want context.Canceled", v.name, err)
		}
	}
}

func TestGetSolver(t *testing.T) {
	solve, err := GetSolver("")
	if err != nil {
		t.Fatal(err)
	}
	g := build(t, graph.BIT_MAP, 4, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 0}})
	if ok, err := solve(context.Background(), g); err != nil || !ok {
		t.Errorf("default version on a 4-cycle: got %v, %v; want true, nil", ok, err)
	}

	for _, version := range []string{"v1", "v2", "v3", "v4", "v5", "v6", "v8", "debug_v1", "debug_v2", "debug_v3", "debug_v4", "debug_v5", "debug_v6", "debug_v8"} {
		if _, err := GetSolver(version); err != nil {
			t.Errorf("version %q: %v", version, err)
		}
	}

	if _, err := GetSolver("v9"); err == nil {
		t.Error("an unknown version should fail")
	}
}

// DebugV1 gives V1's answers, and with the stats on prints one JSON line per call that agrees with them.
func TestDebugV1(t *testing.T) {
	var out bytes.Buffer
	statsEnv, statsOut = true, &out
	defer func() { statsEnv, statsOut = false, os.Stderr }()

	for i := range 300 {
		n := uint32(5 + i%16)
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(n))), n*(n-1)/2), graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}

		want, wantErr := V1(context.Background(), g)
		out.Reset()
		got, err := DebugV1(context.Background(), g)
		if got != want || (err == nil) != (wantErr == nil) {
			t.Fatalf("graph %d: DebugV1 = %v, %v; V1 = %v, %v", i, got, err, want, wantErr)
		}

		var s runStats
		if err := json.Unmarshal(out.Bytes(), &s); err != nil {
			t.Fatalf("graph %d: stats line %q: %v", i, out.String(), err)
		}
		if s.Found != got || (got && (s.Stop != "closed" || s.LineLen != n)) || (err != nil && s.Stop != "error") {
			t.Errorf("graph %d: stats %+v don't match the answer %v, %v", i, s, got, err)
		}
	}
}
