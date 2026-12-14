// Package creator generates graphs. Each strategy lives in its own file and is registered in `creators`,
// which is what `POST /api/graph/:creationStrategy` dispatches on.
//
// Strategies only build through graph.MutableGraph, so every strategy works for every graph kind.
package creator

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"log"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
)

// Builds a graph of `kind` with exactly `vertices` vertices and `edges` edges.
type CreatorFunc func(vertices, edges uint32, kind graph.GraphType) (graph.Graph, error)

// A CreatorFunc that draws every random choice from `r`: the same seed builds the same graph.
type SeededCreatorFunc func(r *rand.Rand, vertices, edges uint32, kind graph.GraphType) (graph.Graph, error)

var creators = map[string]SeededCreatorFunc{
	"hamiltonian":    HamiltonianWith,
	"nonHamiltonian": NonHamiltonianWith,
	"random":         RandomWith,
}

// Returns the seeded creator registered as `strategy` ("hamiltonian", "nonHamiltonian" or "random").
func GetSeededCreator(strategy string) (SeededCreatorFunc, error) {
	create, ok := creators[strategy]
	if !ok {
		names := slices.Sorted(maps.Keys(creators))
		return nil, fmt.Errorf("Invalid creation strategy %q. Expected: %s", strategy, strings.Join(names, ", "))
	}

	return create, nil
}

// Returns the creator registered as `strategy` ("hamiltonian", "nonHamiltonian" or "random"), unseeded.
func GetCreator(strategy string) (CreatorFunc, error) {
	create, err := GetSeededCreator(strategy)
	if err != nil {
		return nil, err
	}

	return func(vertices, edges uint32, kind graph.GraphType) (graph.Graph, error) {
		return create(global, vertices, edges, kind)
	}, nil
}

// Picks the kind for a graph with `vertices` and `edges`: an AdjacencyMatrix when its density is greater
// than `dfm` (Density For Matrix), an AdjacencyList otherwise. Never picks a BitMapGraph.
func KindByDensity(vertices, edges uint32, dfm float32) (graph.GraphType, error) {
	if dfm < 0 {
		return 0, fmt.Errorf("The dfm (Density For Matrix) value must be great or equal to 0")
	}

	if vertices < 2 {
		return 0, fmt.Errorf("The graph should have at least 2 vertices")
	}

	maxEdges := uint64(vertices) * uint64(vertices-1) / 2
	density := float64(edges) / float64(maxEdges)
	log.Printf("Density: %f", density)

	if density > float64(dfm) {
		return graph.MATRIX, nil
	}

	return graph.LIST, nil
}
