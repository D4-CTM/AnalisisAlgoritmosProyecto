package creator

import (
	"backend/lib/structures/graphs/graph"
	"math/rand/v2"
)

// Creates a random connected graph where every vertex has at least 2 edges.
// There is no guarantee the graph is Hamiltonian (nor that it isn't).
//
// It is built as an ear decomposition over the vertices in random order:
//  1. A cycle over the first few vertices.
//  2. Ears: paths of one or more new vertices hung between two distinct, already placed vertices.
//  3. The remaining edges, added at random.
//
// Each vertex enters with exactly 2 edges (in the cycle or in the middle of an ear) and nothing removes edges,
// so the minimum degree is 2 and the graph stays connected at every step.
// A cycle of k vertices costs k edges and an ear of s vertices costs s+1, so the skeleton uses `vertices + ears`
// edges; the amount of ears is random within what `edges` allows, which varies the shape from a single cycle
// (no ears, Hamiltonian) to many short ears hanging from a triangle.
//
// vertices: at least 3. edges: `>= vertices` (the fewest edges with every degree >= 2 is a single cycle).
func Random(vertices, edges uint32, kind graph.GraphType) (graph.Graph, error) {
	if err := validateParams(vertices, edges, 3, vertices); err != nil {
		return nil, err
	}

	g, err := graph.NewEmpty(vertices, kind)
	if err != nil {
		return nil, err
	}

	// Each ear needs at least 1 new vertex and the cycle at least 3.
	ears := rand.Uint32N(min(edges-vertices, vertices-3) + 1)

	// sizes[0] is the cycle, the rest are ears. Start at their minimums and hand out the remaining vertices at random.
	sizes := make([]uint32, ears+1)
	sizes[0] = 3
	for i := 1; i < len(sizes); i++ {
		sizes[i] = 1
	}
	for range vertices - 3 - ears {
		sizes[rand.IntN(len(sizes))]++
	}

	// Random labels, so the structure isn't tied to the vertex order (e.g. the cycle isn't always 0 -> 1 -> 2).
	perm := shuffledVertices(vertices)

	cycle := perm[:sizes[0]]
	for i := range cycle {
		mustAddEdge(g, cycle[i], cycle[(i+1)%len(cycle)])
	}
	placed := sizes[0]

	for _, size := range sizes[1:] {
		// Two distinct, already placed endpoints. Distinct so a 1-vertex ear doesn't need a duplicate edge.
		a := rand.Uint32N(placed)
		b := rand.Uint32N(placed - 1)
		if b >= a {
			b++
		}

		prev := perm[a]
		for _, v := range perm[placed : placed+size] {
			mustAddEdge(g, prev, v)
			prev = v
		}
		mustAddEdge(g, prev, perm[b])

		placed += size
	}

	fillRandomEdges(g, edges-vertices-ears)
	return g, nil
}
