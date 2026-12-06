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

// Draws from math/rand/v2's top-level functions: unseeded and safe for concurrent use.
type globalSource struct{}

// A random number from math/rand/v2's top-level generator.
// Function created by claude
func (globalSource) Uint64() uint64 {
	return rand.Uint64()
}

// The generator of the unseeded creators (Random, Hamiltonian).
var global = rand.New(globalSource{})

// Random positive weight spread across several orders of magnitude: [0.1, 1.1) * 10^[0, 8).
func randomWeight(r *rand.Rand) float32 {
	return float32(math.Pow10(r.IntN(8))) * (r.Float32() + 0.1)
}

// Adds the edge (a, b) with a random weight. The caller guarantees it is new and not a self loop.
func mustAddEdge(r *rand.Rand, g graph.MutableGraph, a, b uint32) {
	if !g.AddEdge(a, b, randomWeight(r)) {
		panic(fmt.Sprintf("creator: edge (%d, %d) was expected to be new", a, b))
	}
}

// Adds `remaining` new random edges between distinct, not yet connected vertices.
// Rejection sampling: fast while the graph is sparse, slows down as it gets close to complete.
func fillRandomEdges(r *rand.Rand, g graph.MutableGraph, remaining uint32) {
	vertices := g.Vertices()
	for remaining > 0 {
		if g.AddEdge(r.Uint32N(vertices), r.Uint32N(vertices), randomWeight(r)) {
			remaining--
		}
	}
}

// Returns 0..n-1 in random order.
func shuffledVertices(r *rand.Rand, n uint32) []uint32 {
	perm := make([]uint32, n)
	for i := range perm {
		perm[i] = uint32(i)
	}
	r.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })

	return perm
}
