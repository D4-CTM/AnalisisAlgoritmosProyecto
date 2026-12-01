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

// Drops the values of a key/value iterator.
func keysOf[K, V any](seq iter.Seq2[K, V]) iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range seq {
			if !yield(k) {
				return
			}
		}
	}
}

func randF32(zeroes int) float32 {
	return float32(math.Pow10(zeroes)) * (rand.Float32() + 0.1)
}

type GraphType uint8

const (
	MATRIX GraphType = iota
	LIST
	BIT_MAP
)

type Graph interface {
	// Returns amount of vertices present in the graph
	Vertices() uint32
	// Returns amount of edges present in the graph
	Edges() uint32
	// Returns underlying structure used to represent the graph
	Data() any
	// Returns the implementation type: Matrix, List or BitMap
	Kind() GraphType
	// Returns an iterator with the idx and weight of each neighboor. Verifies the vertex has more than (> req) the second parameter.
	// Fails on graphs that don't store weights (BitMapGraph).
	WeightedNeighboors(uint32, int) (iter.Seq2[uint32, float32], error)
	// Returns an iterator with the idx of each neighboor. Verifies the vertex has more than (> req) the second parameter
	UnweightedNeighboors(uint32, int) (iter.Seq[uint32], error)
	// Check if it has the src (param 1) vert idx has the target (param 2) vert idx as a neighboor
	HasNeighboor(uint32, uint32) bool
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

// Writes an undirected edge between `from` and `to` with no weight label.
func writeMermaidUnweightedEdge(w io.Writer, from, to uint32) error {
	if _, err := fmt.Fprintf(w, "    n%d --- n%d\n", from, to); err != nil {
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

// Writes an undirected edge between `from` and `to` with no weight label.
func writeDotUnweightedEdge(w io.Writer, from, to uint32) error {
	if _, err := fmt.Fprintf(w, "    n%d -- n%d;\n", from, to); err != nil {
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
// gType: How `data` is encoded. MATRIX = flat row-major []float32, LIST = []map[uint32]float32,
// BIT_MAP = flat row-major []uint64 bitset with ceil(vertices/64) words per row.
func ParseFromJson(r io.Reader, gType GraphType) (Graph, error) {
	dec := json.NewDecoder(r)
	switch gType {
	case MATRIX:
		return parseAdjacencyMatrix(dec)
	case LIST:
		return parseAdjacencyList(dec)
	case BIT_MAP:
		return parseBitMap(dec)
	default:
		return nil, fmt.Errorf("Invalid graph type: %d. Expected: [0,2]", gType)
	}
}

// Validates the vertex/edge counts shared by every generator.
// minEdges is the smallest edge count the generator can satisfy.
func validateGraphParams(vertices, edges, minEdges uint32) error {
	if vertices < 2 {
		return fmt.Errorf("The graph should have at least 2 vertices")
	}

	if edges < minEdges {
		return fmt.Errorf("The amount of edges must be great or equal to %d for %d vertices", minEdges, vertices)
	}

	maxEdges := uint64(vertices) * uint64(vertices-1) / 2
	if uint64(edges) > maxEdges {
		return fmt.Errorf("There are more edges than the graph can handle: %d (max %d)", edges, maxEdges)
	}

	return nil
}

// Validates the shared parameters and returns whether the graph should be backed by an AdjacencyMatrix.
// minEdges is the smallest edge count the generator can satisfy.
func useMatrix(vertices, edges, minEdges uint32, dfm float32) (bool, error) {
	if dfm < 0 {
		return false, fmt.Errorf("The dfm (Density For Matrix) value must be great or equal to 0")
	}

	if err := validateGraphParams(vertices, edges, minEdges); err != nil {
		return false, err
	}

	maxEdges := uint64(vertices) * uint64(vertices-1) / 2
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

	return newHamiltonianGraph(vertices, edges, densityKind(matrix))
}

// Same as CreateHamiltonianGraph, but skips the density calculation and builds the requested `kind`.
// This is the only way to create a BitMapGraph, which stores the connections without weights.
func CreateHamiltonianGraphOfKind(vertices, edges uint32, kind GraphType) (Graph, error) {
	if vertices < 3 {
		return nil, fmt.Errorf("A Hamiltonian graph should have at least 3 vertices")
	}

	if err := validateGraphParams(vertices, edges, vertices); err != nil {
		return nil, err
	}

	return newHamiltonianGraph(vertices, edges, kind)
}

// Builds a Hamiltonian graph of the given kind. Parameters must already be validated.
func newHamiltonianGraph(vertices, edges uint32, kind GraphType) (Graph, error) {
	switch kind {
	case MATRIX:
		return createHamiltonianAdjacencyMatrix(vertices, edges), nil
	case LIST:
		return createHamiltonianAdjacencyList(vertices, edges), nil
	case BIT_MAP:
		return createHamiltonianBitMapGraph(vertices, edges), nil
	default:
		return nil, fmt.Errorf("Invalid graph type: %d. Expected: [0,2]", kind)
	}
}

// Creates a random connected graph: there is a path between every pair of vertices, so no vertex or group
// of vertices is left apart from the rest. There is no guarantee the graph is Hamiltonian.
//
// vertices: Amount of vertices the resulting graph will have (at least 2).
//
// edges: Amount of edges the resulting graph will have. Must be `>= vertices - 1`.
//
// dfm (Density For Matrix): If graph's density > `dfm` it will implement an AdjacencyMatrix instead of a AdjacencyList under the hood.
func CreateRandomGraph(vertices, edges uint32, dfm float32) (Graph, error) {
	matrix, err := useMatrix(vertices, edges, vertices-1, dfm)
	if err != nil {
		return nil, err
	}

	return newRandomGraph(vertices, edges, densityKind(matrix))
}

// Same as CreateRandomGraph, but skips the density calculation and builds the requested `kind`.
// This is the only way to create a BitMapGraph, which stores the connections without weights.
func CreateRandomGraphOfKind(vertices, edges uint32, kind GraphType) (Graph, error) {
	if err := validateGraphParams(vertices, edges, vertices-1); err != nil {
		return nil, err
	}

	return newRandomGraph(vertices, edges, kind)
}

// Builds a random connected graph of the given kind. Parameters must already be validated.
func newRandomGraph(vertices, edges uint32, kind GraphType) (Graph, error) {
	switch kind {
	case MATRIX:
		return createRandomAdjacencyMatrix(vertices, edges), nil
	case LIST:
		return createRandomAdjacencyList(vertices, edges), nil
	case BIT_MAP:
		return createRandomBitMapGraph(vertices, edges), nil
	default:
		return nil, fmt.Errorf("Invalid graph type: %d. Expected: [0,2]", kind)
	}
}

// Maps the result of useMatrix to the kind the density-based constructors build.
func densityKind(matrix bool) GraphType {
	if matrix {
		return MATRIX
	}

	return LIST
}

// Maps a `type` query value to its GraphType: "matrix", "list" or "bitmap".
func ParseGraphType(s string) (GraphType, error) {
	switch s {
	case "matrix":
		return MATRIX, nil
	case "list":
		return LIST, nil
	case "bitmap":
		return BIT_MAP, nil
	default:
		return 0, fmt.Errorf("Invalid graph type %q. Expected: matrix, list or bitmap", s)
	}
}

// Returns the `vertices - 1` edges of a random spanning tree, which connects every vertex.
// Vertices are visited in a random order and each one is attached to a random, already visited vertex,
// so the tree shape varies (paths, stars and everything in between) instead of always being a cycle.
// The edges are distinct, so they can be added directly.
func spanningTreeEdges(vertices uint32) [][2]uint32 {
	perm := make([]uint32, vertices)
	for i := range perm {
		perm[i] = uint32(i)
	}
	rand.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })

	edges := make([][2]uint32, 0, vertices-1)
	for i := uint32(1); i < vertices; i++ {
		parent := perm[rand.Uint32N(i)]
		edges = append(edges, [2]uint32{perm[i], parent})
	}

	return edges
}
