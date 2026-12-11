// Package testgraphs holds the graphs and checks the branching solver's tests share across its packages. Only tests
// import it.
package testgraphs

import (
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// Kinds lists every graph representation the solvers must accept.
var Kinds = []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP}

// HouseEdges is a 5-cycle 0-1-2-3-4 with the chord 0-2: vertices 0 and 2 have degree 3.
var HouseEdges = [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0}, {0, 2}}

// KnownGraph is a hand-built graph whose answer is known.
type KnownGraph struct {
	Name        string
	N           uint32
	Edges       [][2]uint32
	Hamiltonian bool
	// MustFind marks the graphs every pipeline, however few its stages, has to close.
	MustFind bool
}

// Known is the table of hand-built graphs every solver test runs on.
var Known = []KnownGraph{
	{"k4", 4, Complete(4), true, true},
	{"k6", 6, Complete(6), true, true},
	{"c5", 5, Cycle(5), true, true},
	{"c8", 8, Cycle(8), true, true},
	{"house", 5, HouseEdges, true, false},
	{"petersen", 10, Petersen, false, false},
	{"twoTriangles", 6, [][2]uint32{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 5}, {5, 3}, {2, 3}}, false, false},
	// {0, 1} cuts {2, 3} from {4, 5}: a cycle needs a 0-1 path through each side.
	{"twoCutTwoSides", 6, [][2]uint32{{0, 2}, {2, 3}, {3, 1}, {0, 3}, {1, 4}, {4, 5}, {5, 0}, {1, 5}}, true, false},
	// K_{2,3}: {0, 1} leaves three sides, so no cycle.
	{"twoCutThreeSides", 5, [][2]uint32{{0, 2}, {2, 1}, {0, 3}, {3, 1}, {0, 4}, {4, 1}}, false, false},
}

// Petersen is the Petersen graph: 3-regular, 3-connected, and with no Hamiltonian cycle.
var Petersen = [][2]uint32{
	{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0},
	{0, 5}, {1, 6}, {2, 7}, {3, 8}, {4, 9},
	{5, 7}, {7, 9}, {9, 6}, {6, 8}, {8, 5},
}

// Complete returns the edges of K_n.
func Complete(n uint32) [][2]uint32 {
	var edges [][2]uint32
	for u := range n {
		for v := u + 1; v < n; v++ {
			edges = append(edges, [2]uint32{u, v})
		}
	}

	return edges
}

// Cycle returns the edges of C_n.
func Cycle(n uint32) [][2]uint32 {
	var edges [][2]uint32
	for v := range n {
		edges = append(edges, [2]uint32{v, (v + 1) % n})
	}

	return edges
}

// FromEdges builds a graph of the given kind with n vertices and the listed edges.
func FromEdges(t *testing.T, kind graph.GraphType, n uint32, edges [][2]uint32) graph.Graph {
	t.Helper()
	g, err := graph.NewEmpty(n, kind)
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

// Shuffled returns g as a bitmap with its labels permuted by r, so no solver gains from the generator's label order.
func Shuffled(t *testing.T, g graph.Graph, r *rand.Rand) graph.Graph {
	t.Helper()
	n := g.Vertices()
	perm := r.Perm(int(n))

	out, err := graph.NewEmpty(n, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}
	for u := range n {
		for v := u + 1; v < n; v++ {
			if g.HasNeighboor(u, v) {
				out.AddEdge(uint32(perm[u]), uint32(perm[v]), 1)
			}
		}
	}

	return out
}

// Random builds a seeded graph of the strategy with about density·n(n-1)/2 edges, never fewer than n, shuffled.
func Random(t *testing.T, r *rand.Rand, strategy string, n uint32, density float64) graph.Graph {
	t.Helper()
	maxEdges := n * (n - 1) / 2
	edges := min(max(uint32(math.Round(density*float64(maxEdges))), n), maxEdges)

	build, err := creator.GetSeededCreator(strategy)
	if err != nil {
		t.Fatal(err)
	}
	g, err := build(r, n, edges, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	return Shuffled(t, g, r)
}

// ValidCycle checks, edge by edge against g, that cycle visits every vertex of g once and closes.
func ValidCycle(g graph.Graph, cycle []uint32) error {
	n := int(g.Vertices())
	if len(cycle) != n || n < 3 {
		return fmt.Errorf("cycle has %d vertices, the graph %d", len(cycle), n)
	}

	seen := make([]bool, n)
	for i, v := range cycle {
		if int(v) >= n || seen[v] {
			return fmt.Errorf("vertex %d is out of range or repeated", v)
		}
		seen[v] = true

		next := cycle[(i+1)%n]
		if !g.HasNeighboor(v, next) {
			return fmt.Errorf("%d-%d is not an edge of the graph", v, next)
		}
	}

	return nil
}
