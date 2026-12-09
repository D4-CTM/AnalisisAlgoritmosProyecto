package branchshift

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/dfs"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"math/rand/v2"
	"testing"
)

// Against brute force, on random graphs with a cut pair: a cut with 3 or more sides means no cycle, and with 2 sides
// the graph has a cycle exactly when both pieces do.
func TestSplitAgainstBruteForce(t *testing.T) {
	split, tough := 0, 0
	for i := range 2000 {
		n := uint32(6 + i%11)
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(n))), n*(n-1)/2), graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}
		want, err := bruteforce.SolverV2(context.Background(), g)
		if err != nil {
			continue // a vertex with 1 edge or fewer
		}
		d, err := dfs.RunDfs(g, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		if _, cut := d.CutVertex(); cut || uint32(len(d.Order)) < n {
			continue
		}
		a, b, ok := d.CutPair()
		if !ok {
			continue
		}

		parts := sides(d, a, b)
		if len(parts) >= 3 {
			tough++
			if want {
				t.Fatalf("graph %d (n = %d): {%d, %d} has %d sides, but brute force finds a cycle", i, n, a, b, len(parts))
			}
			continue
		}
		if len(parts) != 2 {
			t.Fatalf("graph %d (n = %d): {%d, %d} has %d sides", i, n, a, b, len(parts))
		}

		split++
		both := true
		for _, part := range parts {
			p, err := piece(d, part, a, b)
			if err != nil {
				t.Fatal(err)
			}
			if p.Vertices() >= n {
				t.Fatalf("graph %d (n = %d): a piece has %d vertices", i, n, p.Vertices())
			}
			has, err := bruteforce.SolverV2(context.Background(), p)
			if err != nil {
				t.Fatalf("graph %d (n = %d): piece of %v: %v", i, n, part, err)
			}
			both = both && has
		}
		if both != want {
			t.Fatalf("graph %d (n = %d): pieces at {%d, %d} say %v, brute force says %v", i, n, a, b, both, want)
		}
	}
	t.Logf("%d splits and %d cuts with 3 or more sides checked", split, tough)
}
