// Package drawer renders graphs and BFS trees into text formats (Mermaid, Graphviz DOT, ...).
//
// It only relies on the graph.Graph interface, so a new graph implementation gets every format for free,
// and a new format works for every implementation. Each format lives in its own file.
// Refactored by claude
package drawer

import (
	"backend/lib/structures/graphs/graph"
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

type neighbor struct {
	idx    uint32
	weight float32
}

// Calls `emit` once per undirected edge (i < j), sorted by `i` then `j` so the output is deterministic.
// `weighted` tells whether `w` is meaningful (false for graphs that don't store weights, e.g. BitMapGraph).
//
// Fails if the graph is inconsistent (graph.Validate) or a vertex references a non-existent one.
func forEachEdge(g graph.Graph, emit func(i, j uint32, w float32, weighted bool) error) error {
	if err := g.Validate(); err != nil {
		return err
	}

	v := g.Vertices()
	weighted := g.Weighted()

	var row []neighbor
	for i := range v {
		row = row[:0]

		if weighted {
			seq, _, err := g.WeightedNeighboors(i, -1)
			if err != nil {
				return err
			}
			for j, w := range seq {
				row = append(row, neighbor{j, w})
			}
		} else {
			seq, _, err := g.UnweightedNeighboors(i, -1)
			if err != nil {
				return err
			}
			for j := range seq {
				row = append(row, neighbor{idx: j})
			}
		}

		// Some implementations (AdjacencyList) iterate in random order.
		slices.SortFunc(row, func(a, b neighbor) int { return cmp.Compare(a.idx, b.idx) })

		for _, n := range row {
			if n.idx >= v {
				return fmt.Errorf("Vertex #%d references non-existent vertex #%d", i, n.idx)
			}

			// Each undirected edge is stored twice; emit it once.
			if n.idx > i {
				if err := emit(i, n.idx, n.weight, weighted); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// Formats an edge weight label with 2 decimals.
func formatWeight(w float32) string {
	return strconv.FormatFloat(float64(w), 'f', 2, 32)
}
