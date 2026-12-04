package graph

import (
	"encoding/json"
	"fmt"
	"io"
	"iter"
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
	WeightedNeighboors(uint32, int) (iter.Seq2[uint32, float32], uint32, error)
	// Returns an iterator with the idx of each neighboor. Verifies the vertex has more than (> req) the second parameter
	UnweightedNeighboors(uint32, int) (iter.Seq[uint32], uint32, error)
	// Check if it has the src (param 1) vert idx has the target (param 2) vert idx as a neighboor
	HasNeighboor(uint32, uint32) bool
	// Reports whether the graph stores edge weights. When false, WeightedNeighboors always fails.
	Weighted() bool
	// Fails if the underlying structure is inconsistent with the vertex count.
	// Graphs built by this package are always valid; this guards hand-built ones before they are traversed.
	Validate() error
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

// A Graph that can gain edges. Every implementation satisfies it; it is how the creators build graphs
// without knowing the underlying representation.
type MutableGraph interface {
	Graph
	// Adds the undirected edge (a, b) with weight `w` and reports whether it was added.
	// Returns false for self loops, out of range vertices and edges that already exist.
	// Weighted graphs also reject `w <= 0` (0 means "no edge" in a matrix); unweighted graphs ignore `w`.
	AddEdge(a, b uint32, w float32) bool
}

// Returns a graph of the given kind with `vertices` vertices and no edges.
func NewEmpty(vertices uint32, kind GraphType) (MutableGraph, error) {
	switch kind {
	case MATRIX:
		return newEmptyAdjacencyMatrix(vertices), nil
	case LIST:
		return newEmptyAdjacencyList(vertices), nil
	case BIT_MAP:
		return newEmptyBitMapGraph(vertices), nil
	default:
		return nil, fmt.Errorf("Invalid graph type: %d. Expected: [0,2]", kind)
	}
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
