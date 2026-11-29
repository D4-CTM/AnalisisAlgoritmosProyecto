package graph

import (
	"fmt"
	"iter"
	"log"
	"math/rand/v2"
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

func (al *AdjacencyMatrix) Kind() GrapType {
	return MATRIX
}

func (am *AdjacencyMatrix) Neighboors(idx uint32) (iter.Seq2[uint32, float32], error) {
	if idx >= am.VertCount {
		return nil, fmt.Errorf("Vertex #%d doesn't exist. Current vertex count: %d", idx, am.VertCount)
	}

	pos := idx * am.VertCount
	row := am.Matrix[pos : pos+am.VertCount]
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

func createRandomAdjacencyMatrix(vertices, edges uint32) *AdjacencyMatrix {
	log.Println("Creating: AdjacencyMatrix")

	data := make([]float32, vertices*vertices)

	for i := range vertices {
		next := randF32(rand.IntN(8))
		data[((i+1)%vertices)+(i*vertices)] = next
		data[((i)%vertices)+((i+1)%vertices*vertices)] = next
	}

	remaining := edges - vertices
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

	return &AdjacencyMatrix{
		Matrix:    data,
		VertCount: vertices,
		EdgeCount: edges,
	}
}
