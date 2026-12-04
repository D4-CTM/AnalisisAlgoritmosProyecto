package graph

import (
	"encoding/json"
	"fmt"
	"iter"
	"math"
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

func (am *AdjacencyMatrix) UnweightedNeighboors(idx uint32, req int) (iter.Seq[uint32], uint32, error) {
	seq, count, err := am.WeightedNeighboors(idx, req)
	if err != nil {
		return nil, 0, err
	}

	return keysOf(seq), count, nil
}

func (am *AdjacencyMatrix) WeightedNeighboors(idx uint32, req int) (iter.Seq2[uint32, float32], uint32, error) {
	if idx >= am.VertCount {
		return nil, 0, fmt.Errorf("Vertex #%d doesn't exist. Current vertex count: %d", idx, am.VertCount)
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
		return nil, 0, fmt.Errorf("Vertex #%d needs more than %d edges", idx, req)
	}

	return func(yield func(uint32, float32) bool) {
		for i, cell := range row {
			if cell != 0 {
				if !yield(uint32(i), cell) {
					return
				}
			}
		}
	}, uint32(edges), nil
}

func (am *AdjacencyMatrix) Weighted() bool {
	return true
}

func (am *AdjacencyMatrix) Validate() error {
	v := am.VertCount
	if uint64(len(am.Matrix)) != uint64(v)*uint64(v) {
		return fmt.Errorf("The adjacency matrix has %d cells, expected %d for %d vertices", len(am.Matrix), uint64(v)*uint64(v), v)
	}

	return nil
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

func newEmptyAdjacencyMatrix(vertices uint32) *AdjacencyMatrix {
	return &AdjacencyMatrix{
		Matrix:    make([]float32, uint64(vertices)*uint64(vertices)),
		VertCount: vertices,
	}
}

func (am *AdjacencyMatrix) AddEdge(a, b uint32, w float32) bool {
	v := uint64(am.VertCount)
	if a == b || uint64(a) >= v || uint64(b) >= v || w <= 0 {
		return false
	}

	idx := uint64(a)*v + uint64(b)
	if am.Matrix[idx] != 0 {
		return false
	}

	am.Matrix[idx] = w
	am.Matrix[uint64(b)*v+uint64(a)] = w
	am.EdgeCount++
	return true
}
