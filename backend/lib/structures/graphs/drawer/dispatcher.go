package drawer

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// A text format graphs and BFS trees can be drawn in.
type Format struct {
	// Draws a graph.
	Graph func(graph.Graph) (string, error)
	// Draws a BFS tree.
	Bfs func(*bfs.BfsTree) (string, error)
	// MIME type of the output, e.g. for an HTTP Content-Type header.
	ContentType string
	// File extension of the output, without the dot.
	Extension string
}

var formats = map[string]Format{
	"mermaid": {
		Graph:       Mermaid,
		Bfs:         BfsMermaid,
		ContentType: "text/plain; charset=utf-8", // Mermaid has no registered MIME type
		Extension:   "mmd",
	},
	"dot": {
		Graph:       Dot,
		Bfs:         BfsDot,
		ContentType: "text/vnd.graphviz; charset=utf-8",
		Extension:   "dot",
	},
}

// Returns the format registered as `name` ("mermaid" or "dot").
func GetFormat(name string) (Format, error) {
	f, ok := formats[name]
	if !ok {
		names := slices.Sorted(maps.Keys(formats))
		return Format{}, fmt.Errorf("Invalid drawing format %q. Expected: %s", name, strings.Join(names, ", "))
	}

	return f, nil
}
