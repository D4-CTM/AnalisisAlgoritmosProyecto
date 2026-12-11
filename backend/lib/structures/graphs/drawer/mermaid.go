package drawer

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"fmt"
	"io"
	"strings"
)

// Returns a Mermaid flowchart of the graph. Edges carry their weight as a label unless the graph is unweighted.
// Fails if the underlying structure is inconsistent with the vertex count or the output can't be written.
func Mermaid(g graph.Graph) (string, error) {
	var b strings.Builder
	if err := writeMermaidHeader(&b, "LR", g.Vertices()); err != nil {
		return "", err
	}

	err := forEachEdge(g, func(i, j uint32, w float32, weighted bool) error {
		var err error
		if weighted {
			_, err = fmt.Fprintf(&b, "    n%d ---|%s| n%d\n", i, formatWeight(w), j)
		} else {
			_, err = fmt.Fprintf(&b, "    n%d --- n%d\n", i, j)
		}

		if err != nil {
			return fmt.Errorf("Failed to write mermaid edge (%d, %d): %w", i, j, err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return b.String(), nil
}

// Renders the BFS tree top-down as a Mermaid flowchart.
// Tree edges are arrows (parent --> son); the remaining edges of the graph are dotted lines.
// Vertices that weren't reached from the root are left out.
func BfsMermaid(bt *bfs.BfsTree) (string, error) {
	var b strings.Builder
	b.WriteString("graph TD\n")

	for _, level := range bt.Levels() {
		for _, v := range level {
			if err := writeMermaidVertex(&b, v); err != nil {
				return "", err
			}
		}
	}

	for parent, son := range treeEdges(bt) {
		if _, err := fmt.Fprintf(&b, "    n%d --> n%d\n", parent, son); err != nil {
			return "", fmt.Errorf("Failed to write mermaid tree edge (%d, %d): %w", parent, son, err)
		}
	}

	for u, v := range crossEdges(bt) {
		if _, err := fmt.Fprintf(&b, "    n%d -.- n%d\n", u, v); err != nil {
			return "", fmt.Errorf("Failed to write mermaid cross edge (%d, %d): %w", u, v, err)
		}
	}

	return b.String(), nil
}

// Writes the flowchart header and one circle node per vertex, so isolated vertices are still rendered.
func writeMermaidHeader(w io.Writer, direction string, vertices uint32) error {
	if _, err := fmt.Fprintf(w, "graph %s\n", direction); err != nil {
		return fmt.Errorf("Failed to write mermaid header: %w", err)
	}

	for i := range vertices {
		if err := writeMermaidVertex(w, i); err != nil {
			return err
		}
	}

	return nil
}

func writeMermaidVertex(w io.Writer, v uint32) error {
	if _, err := fmt.Fprintf(w, "    n%d((%d))\n", v, v); err != nil {
		return fmt.Errorf("Failed to write mermaid vertex #%d: %w", v, err)
	}

	return nil
}
