package creator

import (
	bf "backend/lib/solvers/hamiltonian/bruteForce"
	"backend/lib/structures/graphs/graph"
	"context"
	"testing"
)

var nonHamiltonianSizes = []struct {
	name         string
	verts, edges uint32
}{
	{"two triangles", 5, 6},
	{"cycles only", 12, 13},
	{"small", 10, 20},
	{"densest", 10, 31},
	{"bank", 40, 160},
	{"multi word", 65, 130},
}

// Reports whether removing `cut` leaves g disconnected.
func isCutVertex(t *testing.T, g graph.Graph, cut uint32) bool {
	t.Helper()
	start := (cut + 1) % g.Vertices()
	seen := make([]bool, g.Vertices())
	seen[cut], seen[start] = true, true
	stack := []uint32{start}
	reached := uint32(2)
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, n := range neighborsOf(t, g, v) {
			if !seen[n] {
				seen[n] = true
				reached++
				stack = append(stack, n)
			}
		}
	}
	return reached < g.Vertices()
}

func TestNonHamiltonian(t *testing.T) {
	for _, kind := range kinds {
		for _, tc := range nonHamiltonianSizes {
			for range 20 {
				g, err := NonHamiltonian(tc.verts, tc.edges, kind)
				if err != nil {
					t.Fatalf("%s kind %d: %v", tc.name, kind, err)
				}

				for v, d := range checkInvariants(t, g, kind, tc.verts, tc.edges) {
					if d < 2 {
						t.Fatalf("%s kind %d: vertex #%d has %d edges, want >= 2", tc.name, kind, v, d)
					}
				}

				hasCut := false
				for v := range tc.verts {
					if isCutVertex(t, g, v) {
						hasCut = true
						break
					}
				}
				if !hasCut {
					t.Fatalf("%s kind %d: no cut vertex", tc.name, kind)
				}

				if tc.verts <= 20 {
					if ok, err := bf.SolverV2(context.Background(), g); err != nil || ok {
						t.Fatalf("%s kind %d: brute force says %v (err %v), want false", tc.name, kind, ok, err)
					}
				}
			}
		}
	}
}

func TestNonHamiltonianEdgeLimits(t *testing.T) {
	for _, n := range []uint32{5, 6, 10, 40} {
		if _, err := NonHamiltonian(n, n, graph.LIST); err == nil {
			t.Errorf("%d vertices, %d edges: expected an error", n, n)
		}
		if _, err := NonHamiltonian(n, MaxNonHamiltonianEdges(n), graph.LIST); err != nil {
			t.Errorf("%d vertices, max edges: %v", n, err)
		}
		if _, err := NonHamiltonian(n, MaxNonHamiltonianEdges(n)+1, graph.LIST); err == nil {
			t.Errorf("%d vertices, max edges + 1: expected an error", n)
		}
	}
}
