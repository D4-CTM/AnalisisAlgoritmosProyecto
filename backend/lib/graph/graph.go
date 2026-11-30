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

// Parses the `data` field returned by `/api/graph/{random,hamiltonian}` back into a Graph.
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

// Validates the shared parameters and returns whether the graph should be backed by an AdjacencyMatrix.
// minEdges is the smallest edge count the generator can satisfy.
func useMatrix(vertices, edges, minEdges uint32, dfm float32) (bool, error) {
	if dfm < 0 {
		return false, fmt.Errorf("The dfm (Density For Matrix) value must be great or equal to 0")
	}

	if vertices < 2 {
		return false, fmt.Errorf("The graph should have at least 2 vertices")
	}

	if edges < minEdges {
		return false, fmt.Errorf("The amount of edges must be great or equal to %d for %d vertices", minEdges, vertices)
	}

	maxEdges := uint64(vertices) * uint64(vertices-1) / 2
	if uint64(edges) > maxEdges {
		return false, fmt.Errorf("There are more edges than the graph can handle: %d (max %d)", edges, maxEdges)
	}

	density := float64(edges) / float64(maxEdges)
	log.Printf("Density: %f", density)
	return density > float64(dfm), nil
}

// Creates a graph that is guaranteed to be Hamiltonian: every vertex is first placed on a random-weighted
// cycle 0 -> 1 -> ... -> n-1 -> 0 and the remaining edges are added at random.
//
// vertices: Amount of vertices the resulting graph will have (at least 3).
//
// edges: Amount of edges the resulting graph will have. Must be `>= vertices`.
//
// dfm (Density For Matrix): If graph's density > `dfm` it will implement an AdjacencyMatrix instead of a AdjacencyList under the hood.
func CreateHamiltonianGraph(vertices, edges uint32, dfm float32) (Graph, error) {
	if vertices < 3 {
		return nil, fmt.Errorf("A Hamiltonian graph should have at least 3 vertices")
	}

	matrix, err := useMatrix(vertices, edges, vertices, dfm)
	if err != nil {
		return nil, err
	}

	if matrix {
		return createHamiltonianAdjacencyMatrix(vertices, edges), nil
	}

	return createHamiltonianAdjacencyList(vertices, edges), nil
}

// Creates a random graph with no isolated vertices (every vertex has at least 1 edge).
// There is no guarantee the graph is connected or Hamiltonian.
//
// vertices: Amount of vertices the resulting graph will have (at least 2).
//
// edges: Amount of edges the resulting graph will have. Must be `>= ceil(vertices / 2)`.
//
// dfm (Density For Matrix): If graph's density > `dfm` it will implement an AdjacencyMatrix instead of a AdjacencyList under the hood.
func CreateRandomGraph(vertices, edges uint32, dfm float32) (Graph, error) {
	matrix, err := useMatrix(vertices, edges, minCoverEdges(vertices), dfm)
	if err != nil {
		return nil, err
	}

	if matrix {
		return createRandomAdjacencyMatrix(vertices, edges), nil
	}

	return createRandomAdjacencyList(vertices, edges), nil
}

// Smallest amount of edges that leaves no vertex isolated.
func minCoverEdges(vertices uint32) uint32 {
	return (vertices + 1) / 2
}

// Returns ceil(vertices / 2) random pairs that together touch every vertex exactly once,
// except when `vertices` is odd: the last vertex is paired with a random other vertex.
// The pairs are distinct, so they can be added as edges directly.
func coverPairs(vertices uint32) [][2]uint32 {
	perm := make([]uint32, vertices)
	for i := range perm {
		perm[i] = uint32(i)
	}
	rand.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })

	pairs := make([][2]uint32, 0, minCoverEdges(vertices))
	for i := uint32(0); i+1 < vertices; i += 2 {
		pairs = append(pairs, [2]uint32{perm[i], perm[i+1]})
	}

	if vertices%2 == 1 {
		// Any vertex other than the leftover one; its pair can't be repeated since the leftover had no edges.
		last := perm[vertices-1]
		other := perm[rand.Uint32N(vertices-1)]
		pairs = append(pairs, [2]uint32{last, other})
	}

	return pairs
}
