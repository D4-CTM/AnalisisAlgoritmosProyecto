package graph

import (
	o "backend/lib/optional"
	"log"
	"math/rand/v2"
)

type AdjacencyMatrix struct {
	Matrix    []o.Optional[Node]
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

func createRandomAdjacencyMatrix(vertices, edges uint32) (*AdjacencyMatrix, error) {
	log.Println("Creating: AdjacencyMatrix")

	data := make([]o.Optional[Node], vertices*vertices)

	for i := range vertices {
		data[i+(i*vertices)] = o.Of(Node{
			Visited: false,
			Weight: randF32(rand.IntN(8)),
		})
	}

	remaining := edges - vertices
	for remaining > 0 {
		row := rand.Uint32() % vertices
		col := rand.Uint32() % vertices
		target := col + (row * vertices)
		if data[target].HasData() {
			continue
		}

		data[target] = o.Of(Node{
			Visited: false,
			Weight: randF32(rand.IntN(8)),
		})
		remaining -= 1
	}

	return &AdjacencyMatrix{
		Matrix:    data,
		VertCount: vertices,
		EdgeCount: edges,
	}, nil
}
