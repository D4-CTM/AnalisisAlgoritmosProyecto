package drawer

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"fmt"
	"strings"
)

// Returns a Graphviz DOT representation of the graph (undirected `graph`).
// Weights go in `label` only: Graphviz's `weight` attribute must be an integer. Unweighted graphs get no labels.
// Fails if the underlying structure is inconsistent with the vertex count or the output can't be written.
func Dot(g graph.Graph) (string, error) {
	var b strings.Builder
	if _, err := b.WriteString("graph G {\n    node [shape=circle];\n"); err != nil {
		return "", fmt.Errorf("Failed to write dot header: %w", err)
	}

	// One node per vertex, so isolated vertices are still rendered.
	for i := range g.Vertices() {
		if _, err := fmt.Fprintf(&b, "    n%d [label=\"%d\"];\n", i, i); err != nil {
			return "", fmt.Errorf("Failed to write dot vertex #%d: %w", i, err)
		}
	}

	err := forEachEdge(g, func(i, j uint32, w float32, weighted bool) error {
		var err error
		if weighted {
			_, err = fmt.Fprintf(&b, "    n%d -- n%d [label=\"%s\"];\n", i, j, formatWeight(w))
		} else {
			_, err = fmt.Fprintf(&b, "    n%d -- n%d;\n", i, j)
		}

		if err != nil {
			return fmt.Errorf("Failed to write dot edge (%d, %d): %w", i, j, err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	if _, err := b.WriteString("}\n"); err != nil {
		return "", fmt.Errorf("Failed to write dot footer: %w", err)
	}

	return b.String(), nil
}

// Renders the BFS tree top-down as a Graphviz digraph, one rank per BFS level.
// Tree edges are solid arrows (parent -> son); the remaining edges of the graph are dashed, undirected
// and don't affect the layout. The root is highlighted. Vertices that weren't reached from the root are left out.
func BfsDot(bt *bfs.BfsTree) (string, error) {
	var b strings.Builder
	b.WriteString("digraph BFS {\n    rankdir=TB;\n    node [shape=circle];\n")

	for depth, level := range bt.Levels() {
		fmt.Fprintf(&b, "    // Level %d\n    { rank=same;", depth)
		for _, v := range level {
			fmt.Fprintf(&b, " n%d;", v)
		}
		b.WriteString(" }\n")

		for _, v := range level {
			if v == bt.Root {
				fmt.Fprintf(&b, "    n%d [label=\"%d\", style=filled, fillcolor=lightblue];\n", v, v)
			} else {
				fmt.Fprintf(&b, "    n%d [label=\"%d\"];\n", v, v)
			}
		}
	}

	for parent, son := range treeEdges(bt) {
		if _, err := fmt.Fprintf(&b, "    n%d -> n%d;\n", parent, son); err != nil {
			return "", fmt.Errorf("Failed to write dot tree edge (%d, %d): %w", parent, son, err)
		}
	}

	for u, v := range crossEdges(bt) {
		if _, err := fmt.Fprintf(&b, "    n%d -> n%d [dir=none, style=dashed, color=gray, constraint=false];\n", u, v); err != nil {
			return "", fmt.Errorf("Failed to write dot cross edge (%d, %d): %w", u, v, err)
		}
	}

	b.WriteString("}\n")
	return b.String(), nil
}
