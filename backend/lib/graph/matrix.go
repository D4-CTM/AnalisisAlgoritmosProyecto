package graph

import (
	"encoding/json"
	"fmt"
	"iter"
	"log"
	"math"
	"math/rand/v2"
	"strings"
)

type AdjacencyMatrix struct {
	Matrix    []float32
	VertCount uint32
	EdgeCount uint32
}

func (am *AdjacencyMatrix) Vertices() uint32 {
	return am.VertCount
}

func (am *AdjacencyMatrix) Edges() uint32 {
	return am.EdgeCount
}

func (am *AdjacencyMatrix) Data() any {
	return am.Matrix
}

func (am *AdjacencyMatrix) Kind() GraphType {
	return MATRIX
}

func (am *AdjacencyMatrix) HasNeighboor(src uint32, target uint32) bool {
	if src >= am.VertCount || target >= am.VertCount {
		return false
	}

	return am.Matrix[src*am.VertCount+target] > 0
}

func (am *AdjacencyMatrix) UnweightedNeighboors(idx uint32, req int) (iter.Seq[uint32], error) {
	seq, err := am.WeightedNeighboors(idx, req)
	if err != nil {
		return nil, err
	}

	return keysOf(seq), nil
}

func (am *AdjacencyMatrix) WeightedNeighboors(idx uint32, req int) (iter.Seq2[uint32, float32], error) {
	if idx >= am.VertCount {
		return nil, fmt.Errorf("Vertex #%d doesn't exist. Current vertex count: %d", idx, am.VertCount)
	}

	pos := idx * am.VertCount
	row := am.Matrix[pos : pos+am.VertCount]

	edges := 0
	for _, col := range row {
		if col > 0 {
			edges += 1
		}
	}

	if edges <= req {
		return nil, fmt.Errorf("Vertex #%d needs more than %d edges", idx, req)
	}

	return func(yield func(uint32, float32) bool) {
		for i, cell := range row {
			if cell != 0 {
				if !yield(uint32(i), cell) {
					return
				}
			}
		}
	}, nil
}

func (am *AdjacencyMatrix) ToMermaid() (string, error) {
	v := am.VertCount
	if uint64(len(am.Matrix)) != uint64(v)*uint64(v) {
		return "", fmt.Errorf("The adjacency matrix has %d cells, expected %d for %d vertices", len(am.Matrix), uint64(v)*uint64(v), v)
	}

	var b strings.Builder
	if err := writeMermaidHeader(&b, v); err != nil {
		return "", err
	}

	for i := range v {
		// Only the upper triangle: the matrix is symmetric.
		for j := i + 1; j < v; j++ {
			if w := am.Matrix[i*v+j]; w != 0 {
				if err := writeMermaidEdge(&b, i, j, w); err != nil {
					return "", err
				}
			}
		}
	}

	return b.String(), nil
}

func (am *AdjacencyMatrix) ToDot() (string, error) {
	v := am.VertCount
	if uint64(len(am.Matrix)) != uint64(v)*uint64(v) {
		return "", fmt.Errorf("The adjacency matrix has %d cells, expected %d for %d vertices", len(am.Matrix), uint64(v)*uint64(v), v)
	}

	var b strings.Builder
	if err := writeDotHeader(&b, v); err != nil {
		return "", err
	}

	for i := range v {
		// Only the upper triangle: the matrix is symmetric.
		for j := i + 1; j < v; j++ {
			if w := am.Matrix[i*v+j]; w != 0 {
				if err := writeDotEdge(&b, i, j, w); err != nil {
					return "", err
				}
			}
		}
	}

	if err := writeDotFooter(&b); err != nil {
		return "", err
	}

	return b.String(), nil
}

func parseAdjacencyMatrix(dec *json.Decoder) (*AdjacencyMatrix, error) {
	var m []float32
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("Invalid adjacency matrix JSON: %w", err)
	}

	n := len(m)
	if n == 0 {
		return nil, fmt.Errorf("The graph should have at least 1 vertex")
	}

	v := uint32(math.Sqrt(float64(n)))
	if int(v*v) != n {
		return nil, fmt.Errorf("The adjacency matrix is not square: %d cells", n)
	}

	var edges uint32
	for i := range v {
		if m[i*v+i] != 0 {
			return nil, fmt.Errorf("Self loops are not allowed: vertex #%d", i)
		}

		for j := i + 1; j < v; j++ {
			w := m[i*v+j]
			if w != m[j*v+i] {
				return nil, fmt.Errorf("The adjacency matrix is not symmetric at (%d, %d)", i, j)
			}

			if w < 0 {
				return nil, fmt.Errorf("Negative weight %f at (%d, %d)", w, i, j)
			}

			if w != 0 {
				edges++
			}
		}
	}

	return &AdjacencyMatrix{
		Matrix:    m,
		VertCount: v,
		EdgeCount: edges,
	}, nil
}

func createHamiltonianAdjacencyMatrix(vertices, edges uint32) *AdjacencyMatrix {
	log.Println("Creating: AdjacencyMatrix")

	data := make([]float32, vertices*vertices)

	for i := range vertices {
		next := randF32(rand.IntN(8))
		data[((i+1)%vertices)+(i*vertices)] = next
		data[((i)%vertices)+((i+1)%vertices*vertices)] = next
	}

	fillRandomMatrixEdges(data, vertices, edges-vertices)

	return &AdjacencyMatrix{
		Matrix:    data,
		VertCount: vertices,
		EdgeCount: edges,
	}
}

func createRandomAdjacencyMatrix(vertices, edges uint32) *AdjacencyMatrix {
	log.Println("Creating: AdjacencyMatrix")

	data := make([]float32, vertices*vertices)

	treeEdges := spanningTreeEdges(vertices)
	for _, p := range treeEdges {
		w := randF32(rand.IntN(8))
		data[p[0]*vertices+p[1]] = w
		data[p[1]*vertices+p[0]] = w
	}

	fillRandomMatrixEdges(data, vertices, edges-uint32(len(treeEdges)))

	return &AdjacencyMatrix{
		Matrix:    data,
		VertCount: vertices,
		EdgeCount: edges,
	}
}

// Adds `remaining` new random edges between distinct, not yet connected vertices.
func fillRandomMatrixEdges(data []float32, vertices, remaining uint32) {
	for remaining > 0 {
		row := rand.Uint32N(vertices)
		col := rand.Uint32N(vertices)
		if row == col {
			continue
		}

		idx := row*vertices + col
		if data[idx] != 0 {
			continue
		}

		w := randF32(rand.IntN(8))
		data[idx] = w
		data[col*vertices+row] = w
		remaining -= 1
	}
}
