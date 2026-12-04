package creator

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"math"
	"math/rand/v2"
)

// Validates the vertex/edge counts. `minVertices` and `minEdges` are the smallest the strategy can satisfy.
func validateParams(vertices, edges, minVertices, minEdges uint32) error {
	if vertices < minVertices {
		return fmt.Errorf("The graph should have at least %d vertices", minVertices)
	}

	if edges < minEdges {
		return fmt.Errorf("The amount of edges must be great or equal to %d for %d vertices", minEdges, vertices)
	}

	maxEdges := uint64(vertices) * uint64(vertices-1) / 2
	if uint64(edges) > maxEdges {
		return fmt.Errorf("There are more edges than the graph can handle: %d (max %d)", edges, maxEdges)
	}

	return nil
}

// Random positive weight spread across several orders of magnitude: [0.1, 1.1) * 10^[0, 8).
func randomWeight() float32 {
	return float32(math.Pow10(rand.IntN(8))) * (rand.Float32() + 0.1)
}

// Adds the edge (a, b) with a random weight. The caller guarantees it is new and not a self loop.
func mustAddEdge(g graph.MutableGraph, a, b uint32) {
	if !g.AddEdge(a, b, randomWeight()) {
		panic(fmt.Sprintf("creator: edge (%d, %d) was expected to be new", a, b))
	}
}

// Adds `remaining` new random edges between distinct, not yet connected vertices.
// Rejection sampling: fast while the graph is sparse, slows down as it gets close to complete.
func fillRandomEdges(g graph.MutableGraph, remaining uint32) {
	vertices := g.Vertices()
	for remaining > 0 {
		if g.AddEdge(rand.Uint32N(vertices), rand.Uint32N(vertices), randomWeight()) {
			remaining--
		}
	}
}

// Returns 0..n-1 in random order.
func shuffledVertices(n uint32) []uint32 {
	perm := make([]uint32, n)
	for i := range perm {
		perm[i] = uint32(i)
	}
	rand.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })

	return perm
}
