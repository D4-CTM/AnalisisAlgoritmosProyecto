package creator

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"math/rand/v2"
)

// Creates a connected graph, every vertex with at least 2 edges, that is guaranteed NOT to be Hamiltonian.
//
// It is two blocks that share a single cut vertex. Each block starts as a cycle through the cut vertex, and the
// remaining edges are added at random inside the blocks, never between them. A Hamiltonian cycle would have to cross
// from one block to the other and back, passing through the cut vertex twice, so none exists. Vertex labels are
// shuffled, so neither the blocks nor the cut vertex can be read from the labels.
//
// vertices: at least 5 (two triangles). edges: `>= vertices + 1` (the two cycles) and at most
// MaxNonHamiltonianEdges(vertices).
func NonHamiltonian(vertices, edges uint32, kind graph.GraphType) (graph.Graph, error) {
	return NonHamiltonianWith(global, vertices, edges, kind)
}

// Most edges a NonHamiltonian graph of `vertices` can hold: the blocks are as uneven as they can be, a triangle and
// `vertices - 2` vertices, each complete.
func MaxNonHamiltonianEdges(vertices uint32) uint32 {
	return blockCapacity(vertices, 3)
}

// Edges that fit in two complete blocks, one of `small` vertices, sharing one vertex among `vertices`.
func blockCapacity(vertices, small uint32) uint32 {
	large := vertices + 1 - small
	return small*(small-1)/2 + large*(large-1)/2
}

// NonHamiltonian, drawing every choice from `r`: the same seed gives the same graph.
//
// Function created by claude
func NonHamiltonianWith(r *rand.Rand, vertices, edges uint32, kind graph.GraphType) (graph.Graph, error) {
	if err := validateParams(vertices, edges, 5, vertices+1); err != nil {
		return nil, err
	}
	if maxEdges := MaxNonHamiltonianEdges(vertices); edges > maxEdges {
		return nil, fmt.Errorf("There are more edges than a non-Hamiltonian graph of %d vertices can hold: %d (max %d)", vertices, edges, maxEdges)
	}

	g, err := graph.NewEmpty(vertices, kind)
	if err != nil {
		return nil, err
	}

	// The smaller block gets `small` vertices, cut vertex included. Evener blocks hold fewer edges, so only sizes
	// whose blocks still fit `edges` are drawn.
	largest := uint32(3)
	for largest+1 <= (vertices+1)/2 && blockCapacity(vertices, largest+1) >= edges {
		largest++
	}
	small := 3 + r.Uint32N(largest-2)

	// perm[0] is the cut vertex, perm[1:small] the rest of the small block, perm[small:] the rest of the large one.
	perm := shuffledVertices(r, vertices)
	cut := perm[0]
	blocks := [][]uint32{perm[1:small], perm[small:]}
	blockOf := make([]int, vertices)
	for b, members := range blocks {
		prev := cut
		for _, v := range members {
			blockOf[v] = b
			mustAddEdge(r, g, prev, v)
			prev = v
		}
		mustAddEdge(r, g, prev, cut)
	}

	// Same rejection sampling as fillRandomEdges, keeping only pairs inside one block.
	for remaining := edges - vertices - 1; remaining > 0; {
		a, b := r.Uint32N(vertices), r.Uint32N(vertices)
		if a != cut && b != cut && blockOf[a] != blockOf[b] {
			continue
		}
		if g.AddEdge(a, b, randomWeight(r)) {
			remaining--
		}
	}

	return g, nil
}
