package graph

import (
	o "backend/lib/optional"
	"log"
	"math/rand/v2"
)

type AdjacencyMatrix struct {
	Matrix    []o.Optional[float32]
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

func createRandomAdjacencyMatrix(vertices, edges uint32) *AdjacencyMatrix {
	log.Println("Creating: AdjacencyMatrix")

	data := make([]o.Optional[float32], vertices*vertices)

	for i := range vertices {
		next := randF32(rand.IntN(8))
		data[((i+1)%vertices)+(i*vertices)] = o.Of(next)
		data[((i)%vertices)+((i+1)%vertices*vertices)] = o.Of(next)
	}

	remaining := edges - vertices
	for remaining > 0 {
		row := rand.Uint32N(vertices)
		col := rand.Uint32N(vertices)
		if row == col {
			continue
		}

		idx := row*vertices + col
		if data[idx].HasData() {
			continue
		}

		w := o.Of(randF32(rand.IntN(8)))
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
