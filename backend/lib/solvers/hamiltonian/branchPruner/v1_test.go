package branchpruner

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"math/rand/v2"
	"slices"
	"testing"
)

// The line through the root: one son's chain reversed, the root, then the other son's chain.
func line(b *bfs.BfsTree, root uint32) []uint32 {
	out := []uint32{}
	for i, son := range b.Sons[root] {
		cur := son
		br, _ := b.ChainFrom(&cur)
		chain := slices.Collect(br)
		if i == 0 {
			slices.Reverse(chain)
			out = append(chain, root)
		} else {
			out = append(out, chain...)
		}
	}
	return out
}

// Every cycle V1 reports must be a real one, checked against the graph, not the tree.
func TestV1CyclesAreValid(t *testing.T) {
	found, hamiltonian := 0, 0

	for i := range 3000 {
		n := uint32(5 + i%16)
		kind := []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP}[i%3]
		edges := n + uint32(rand.IntN(int(n)))

		g, err := creator.Hamiltonian(n, min(edges, n*(n-1)/2), kind)
		if i%2 == 1 {
			g, err = creator.Random(n, min(edges, n*(n-1)/2), kind)
		}
		if err != nil {
			t.Fatal(err)
		}

		// A random root: the generated cycle is always 0→1→…→n-1.
		root := uint32(rand.IntN(int(n)))
		b, err := bfs.CreateBfsTree(g, root, 1, true)
		if err != nil {
			continue // a vertex with ≤ 1 edge, or disconnected
		}

		if err := prune(context.Background(), b, root); err != nil {
			t.Fatal(err)
		}

		if ham, _ := bruteforce.SolverV2(context.Background(), g); ham {
			hamiltonian++
		}
		if !isCycle(b, root) {
			continue
		}
		found++

		l := line(b, root)
		if len(l) != int(n) {
			t.Fatalf("graph %d: line %v doesn't cover %d vertices", i, l, n)
		}
		for j := range l {
			if !g.HasNeighboor(l[j], l[(j+1)%len(l)]) {
				t.Fatalf("graph %d: line %v uses the missing edge %d-%d", i, l, l[j], l[(j+1)%len(l)])
			}
		}
	}

	t.Logf("cycles found on %d of %d Hamiltonian graphs", found, hamiltonian)
}

// A cancelled context stops the pruning before its first pass.
func TestV1Cancelled(t *testing.T) {
	g, err := creator.Random(30, 45, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := V1(ctx, g, 0, true); err != context.Canceled {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
