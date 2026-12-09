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

// adjOf returns the adjacency of the graph on `n` vertices with `edges`.
func adjOf(n int, edges [][2]uint32) [][]uint32 {
	adj := make([][]uint32, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		adj[e[1]] = append(adj[e[1]], e[0])
	}
	return adj
}

func TestPropagate(t *testing.T) {
	cases := []struct {
		name           string
		n              int
		edges          [][2]uint32
		decided, found bool
		gone           [][2]uint32 // edges that must be deleted when not decided
	}{
		// 0 1 2 3 is a cycle of degree-2 vertices: forced all the way round
		{"square", 4, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 0}}, true, true, nil},
		// Two triangles 0 1 2 and 3 4 5 joined by 2-3: 0 and 1 force a short cycle 0 1 2
		{"two triangles", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}, {2, 3}}, true, false, nil},
		// K4 plus a degree-2 vertex 4 on 0 and 1: 4 forces 0-4 and 4-1, so the chain 0 4 1 deletes 0-1
		{"chain end edge", 5, [][2]uint32{{0, 1}, {0, 2}, {0, 3}, {1, 2}, {1, 3}, {2, 3}, {4, 0}, {4, 1}}, false, false, [][2]uint32{{0, 1}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			left, decided, found, err := propagate(context.Background(), adjOf(tc.n, tc.edges))
			if err != nil {
				t.Fatal(err)
			}
			if decided != tc.decided || found != tc.found {
				t.Fatalf("decided %v found %v, want %v %v", decided, found, tc.decided, tc.found)
			}
			for _, e := range tc.gone {
				if slices.Contains(left[e[0]], e[1]) || slices.Contains(left[e[1]], e[0]) {
					t.Errorf("edge %d-%d is still there: %v", e[0], e[1], left)
				}
			}
		})
	}
}

// propagate only deletes edges no Hamiltonian cycle uses, and settles the answer only rightly: brute force agrees on
// the graph left and on the original.
func TestPropagateAgainstBruteForce(t *testing.T) {
	decidedCount, removed := 0, 0
	for i := range 600 {
		n := uint32(4 + i%10)
		maxEdges := n * (n - 1) / 2
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(n))), maxEdges), graph.BIT_MAP)
		if i%2 == 1 {
			g, err = creator.Hamiltonian(n, min(n+uint32(rand.IntN(int(n))), maxEdges), graph.BIT_MAP)
		}
		if err != nil {
			t.Fatal(err)
		}
		d, err := dfs.RunDfs(g, 0, -1)
		if err != nil {
			t.Fatal(err)
		}
		if uint32(len(d.Order)) < n || slices.ContainsFunc(d.Adj, func(ns []uint32) bool { return len(ns) < 2 }) {
			continue
		}

		want, err := bruteforce.SolverV2(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		left, decided, found, err := propagate(context.Background(), d.Adj)
		if err != nil {
			t.Fatal(err)
		}
		if decided {
			decidedCount++
			if found != want {
				t.Fatalf("graph %d: propagate decided %v, brute force says %v", i, found, want)
			}
			continue
		}

		for v := range left {
			removed += len(d.Adj[v]) - len(left[v])
		}
		rest, err := graphOf(left)
		if err != nil {
			t.Fatal(err)
		}
		got, err := bruteforce.SolverV2(context.Background(), rest)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("graph %d: brute force says %v on the graph left, %v on the original", i, got, want)
		}
	}
	t.Logf("%d graphs decided by forcing alone, %d edges deleted on the rest", decidedCount, removed/2)
}

func TestPropagateCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, _, err := propagate(ctx, adjOf(4, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 0}})); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}
