package creator

import (
	"backend/lib/structures/graphs/graph"
	"math/rand/v2"
)

// Creates a graph that is guaranteed to be Hamiltonian: every vertex is first placed on the cycle
// 0 -> 1 -> ... -> n-1 -> 0 and the remaining edges are added at random.
//
// vertices: at least 3. edges: `>= vertices`.
func Hamiltonian(vertices, edges uint32, kind graph.GraphType) (graph.Graph, error) {
	return HamiltonianWith(global, vertices, edges, kind)
}

// Hamiltonian, drawing every choice from `r`: the same seed gives the same graph.
func HamiltonianWith(r *rand.Rand, vertices, edges uint32, kind graph.GraphType) (graph.Graph, error) {
	if err := validateParams(vertices, edges, 3, vertices); err != nil {
		return nil, err
	}

	g, err := graph.NewEmpty(vertices, kind)
	if err != nil {
		return nil, err
	}

	for i := range vertices {
		mustAddEdge(r, g, i, (i+1)%vertices)
	}

	fillRandomEdges(r, g, edges-vertices)
	return g, nil
}
