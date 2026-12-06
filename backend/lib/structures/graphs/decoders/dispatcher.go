// Package decoders reads graphs written in community formats (TSPLIB's HCP, graph6) into any graph.Graph kind.
// Each format lives in its own file and is registered in `decoders`.
package decoders

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// Reads one graph from `r` and builds it as `kind`. Every edge gets weight 1.
type DecoderFunc func(r io.Reader, kind graph.GraphType) (graph.Graph, error)

var decoders = map[string]DecoderFunc{
	"hcp":    Hcp,
	"graph6": Graph6,
}

// Returns the decoder registered as `format` ("hcp" or "graph6").
func GetDecoder(format string) (DecoderFunc, error) {
	decode, ok := decoders[format]
	if !ok {
		names := slices.Sorted(maps.Keys(decoders))
		return nil, fmt.Errorf("Invalid decoder %q. Expected: %s", format, strings.Join(names, ", "))
	}

	return decode, nil
}

// Adds the edge (a, b) to `g`, failing on self loops and vertices outside [0, g.Vertices()).
// Repeated edges are skipped.
// Function created by claude
func addEdge(g graph.MutableGraph, a, b uint64) error {
	if a >= uint64(g.Vertices()) || b >= uint64(g.Vertices()) {
		return fmt.Errorf("The edge (%d, %d) references a vertex outside [0, %d)", a, b, g.Vertices())
	}
	if a == b {
		return fmt.Errorf("Self loops are not allowed: vertex #%d", a)
	}

	g.AddEdge(uint32(a), uint32(b), 1)
	return nil
}
