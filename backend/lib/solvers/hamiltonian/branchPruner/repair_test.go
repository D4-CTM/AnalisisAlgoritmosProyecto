package branchpruner

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"bytes"
	"context"
	"math/rand/v2"
	"testing"
)

// tugOfWar has one Hamiltonian cycle. From roots 0 and 8, V1 ends on a line rotations can't close.
func TestDevV1TugOfWar(t *testing.T) {
	g, err := graph.ParseFromJson(bytes.NewReader([]byte(`[280,1568,1040,33,133,10,768,2320,193,2114,6,640]`)), graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	for root := range g.Vertices() {
		ok, err := DevV1(context.Background(), g, root, true)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Errorf("root %d: no cycle found", root)
		}
	}
}

// Every cycle devPrune reports is a real one, and it finds every cycle prune finds.
func TestDevV1CyclesAreValid(t *testing.T) {
	found, foundV1, hamiltonian := 0, 0, 0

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
		v1 := b.Copy()

		if err := devPrune(context.Background(), b, root); err != nil {
			t.Fatal(err)
		}
		if err := prune(context.Background(), v1, root); err != nil {
			t.Fatal(err)
		}

		if ham, _ := bruteforce.SolverV2(context.Background(), g); ham {
			hamiltonian++
		}
		if isCycle(v1, root) {
			foundV1++
			if !isCycle(b, root) {
				t.Fatalf("graph %d: V1 found a cycle and DevV1 didn't", i)
			}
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

	t.Logf("cycles found on %d (V1: %d) of %d Hamiltonian graphs", found, foundV1, hamiltonian)
}

// A cancelled context stops the pruning before its first pass.
func TestDevV1Cancelled(t *testing.T) {
	g, err := creator.Random(30, 45, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := DevV1(ctx, g, 0, true); err != context.Canceled {
		t.Errorf("got %v, want context.Canceled", err)
	}
}

// The answer shouldn't depend on the root: on every Hamiltonian graph, every root is tried, and DevV1 must find the
// cycle from all of them. V1's misses are only counted. The seed is fixed, so the graphs repeat.
func TestDevV1EveryRoot(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	graphs, missV1, missDev := 0, 0, 0

	for i := range 3000 {
		n := uint32(5 + i%16)
		edges := n + uint32(r.IntN(int(n)))

		g, err := creator.HamiltonianWith(r, n, min(edges, n*(n-1)/2), graph.BIT_MAP)
		if i%2 == 1 {
			g, err = creator.RandomWith(r, n, min(edges, n*(n-1)/2), graph.BIT_MAP)
		}
		if err != nil {
			t.Fatal(err)
		}
		if ham, err := bruteforce.SolverV2(context.Background(), g); err != nil || !ham {
			continue
		}
		graphs++

		var rootsV1, rootsDev []uint32
		for root := range n {
			if ok, _ := V1(context.Background(), g, root, true); !ok {
				rootsV1 = append(rootsV1, root)
			}
			if ok, _ := DevV1(context.Background(), g, root, true); !ok {
				rootsDev = append(rootsDev, root)
			}
		}

		if len(rootsV1) > 0 {
			missV1++
		}
		if len(rootsDev) > 0 {
			missDev++
			t.Errorf("graph %d: %v misses from roots %v (V1: %v)", i, g.Data(), rootsDev, rootsV1)
		}
	}

	t.Logf("graphs missed from some root: V1 %d, DevV1 %d, of %d Hamiltonian graphs", missV1, missDev, graphs)
}
