package creator

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"math/rand/v2"
)

// Creates an undirected graph of `kind` with `vertices` vertices and `edges` edges that is
// guaranteed to contain at least one clique of size `k`, with vertex labels shuffled.
//
// `k` must be in `[1, vertices]`, and `edges >= k*(k-1)/2`.
func Clique(vertices, edges, k uint32, kind graph.GraphType) (graph.Graph, error) {
	return CliqueWith(global, vertices, edges, k, kind)
}

// Clique, drawing every random choice from `r`: the same seed gives the same graph.
func CliqueWith(r *rand.Rand, vertices, edges, k uint32, kind graph.GraphType) (graph.Graph, error) {
	if k == 0 {
		return nil, fmt.Errorf("Target clique size k must be at least 1")
	}
	if k > vertices {
		return nil, fmt.Errorf("Target clique size k (%d) cannot exceed vertices (%d)", k, vertices)
	}

	cliqueEdges := k * (k - 1) / 2
	if err := validateParams(vertices, edges, 1, cliqueEdges); err != nil {
		return nil, err
	}

	g, err := graph.NewEmpty(vertices, kind)
	if err != nil {
		return nil, err
	}

	// Plant the k-clique on `k` randomly chosen vertices so labels are not biased to 0..k-1.
	perm := r.Perm(int(vertices))
	for i := range k {
		for j := i + 1; j < k; j++ {
			mustAddEdge(r, g, uint32(perm[i]), uint32(perm[j]))
		}
	}

	fillRandomEdges(r, g, edges-cliqueEdges)
	return g, nil
}
