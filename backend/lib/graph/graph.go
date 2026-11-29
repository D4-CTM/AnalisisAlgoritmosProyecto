package graph

import (
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
)

func randF32(zeroes int) float32 {
	return float32(math.Pow10(zeroes)) * (rand.Float32() + 0.1)
}

type GraphType uint8

const (
	MATRIX GraphType = iota
	LIST
)

type Graph interface {
	// Returns amount of vertices present in the graph
	Vertices() uint32
	// Returns amount of edges present in the graph
	Edges() uint32
	// Returns underlying structure used to represent the graph
	Data() any
	// Returns the implementation type: Matrix or List
	Kind() GraphType
	// Returns an iterator with the idx and weight of each node
	Neighboors(idx uint32) (iter.Seq2[uint32, float32], error)
	// Return a mermaid representation of the graph.
	// Fails if the underlying structure is inconsistent with the vertex count or the output can't be written.
	ToMermaid() (string, error)
	// Return a Graphviz DOT representation of the graph (undirected `graph`).
	// Fails if the underlying structure is inconsistent with the vertex count or the output can't be written.
	ToDot() (string, error)
}

// Writes the flowchart header and one circle node per vertex, so isolated vertices are still rendered.
func writeMermaidHeader(w io.Writer, vertices uint32) error {
	if _, err := io.WriteString(w, "graph LR\n"); err != nil {
		return fmt.Errorf("Failed to write mermaid header: %w", err)
	}

	for i := range vertices {
		if _, err := fmt.Fprintf(w, "    n%d((%d))\n", i, i); err != nil {
			return fmt.Errorf("Failed to write mermaid vertex #%d: %w", i, err)
		}
	}

	return nil
}

// Writes an undirected weighted edge between `from` and `to`.
func writeMermaidEdge(w io.Writer, from, to uint32, weight float32) error {
	if _, err := fmt.Fprintf(w, "    n%d ---|%s| n%d\n", from, strconv.FormatFloat(float64(weight), 'f', 2, 32), to); err != nil {
		return fmt.Errorf("Failed to write mermaid edge (%d, %d): %w", from, to, err)
	}

	return nil
}

// Opens an undirected DOT graph and writes one circle node per vertex, so isolated vertices are still rendered.
func writeDotHeader(w io.Writer, vertices uint32) error {
	if _, err := io.WriteString(w, "graph G {\n    node [shape=circle];\n"); err != nil {
		return fmt.Errorf("Failed to write dot header: %w", err)
	}

	for i := range vertices {
		if _, err := fmt.Fprintf(w, "    n%d [label=\"%d\"];\n", i, i); err != nil {
			return fmt.Errorf("Failed to write dot vertex #%d: %w", i, err)
		}
	}

	return nil
}

// Writes an undirected weighted edge between `from` and `to`.
// The weight goes in `label` only: Graphviz's `weight` attribute must be an integer.
func writeDotEdge(w io.Writer, from, to uint32, weight float32) error {
	if _, err := fmt.Fprintf(w, "    n%d -- n%d [label=\"%s\"];\n", from, to, strconv.FormatFloat(float64(weight), 'f', 2, 32)); err != nil {
		return fmt.Errorf("Failed to write dot edge (%d, %d): %w", from, to, err)
	}

	return nil
}

// Closes the DOT graph opened by writeDotHeader.
func writeDotFooter(w io.Writer) error {
	if _, err := io.WriteString(w, "}\n"); err != nil {
		return fmt.Errorf("Failed to write dot footer: %w", err)
	}

	return nil
}

// Parses the `data` field returned by `/api/graph` back into a Graph.
//
// r: Reader with the raw JSON of the `data` field (e.g. a request body).
//
// gType: How `data` is encoded. MATRIX = flat row-major []float32, LIST = []map[uint32]float32.
func ParseFromJson(r io.Reader, gType GraphType) (Graph, error) {
	dec := json.NewDecoder(r)
	switch gType {
	case MATRIX:
		return parseAdjacencyMatrix(dec)
	case LIST:
		return parseAdjacencyList(dec)
	default:
		return nil, fmt.Errorf("Invalid graph type: %d. Expected: [0,1]", gType)
	}
}

// vertices: Amount of vertices the resulting graph will have.
//
// edges: Amount of edges the resulting graph will have.
//
// dfm (Density For Matrix): If graph's density > `d` it will implement an AdjacencyMatrix instead of a AdjacencyList under the hood.
func CreateGraph(vertices, edges uint32, dfm float32) (Graph, error) {
	if dfm < 0 {
		return nil, fmt.Errorf("The dfm (Density For Matrix) value must be great or equal to 0")
	}

	if vertices == 0 {
		return nil, fmt.Errorf("The graph should have at least 1 vertex")
	}

	if vertices > edges {
		return nil, fmt.Errorf("The amount of edges must be great or equal to the amount of nodes")
	}

	if edges > (vertices*(vertices-1))/2 {
		return nil, fmt.Errorf("There are more edges than the graph can handle: %d", edges)
	}

	density := float32(2*edges) / float32(vertices*(vertices-1))
	log.Printf("Density: %f", density)
	if density > dfm {
		return createRandomAdjacencyMatrix(vertices, edges), nil
	}

	return createRandomAdjacencyList(vertices, edges), nil
}
