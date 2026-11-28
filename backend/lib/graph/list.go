package graph

import (
	"log"
	"math/rand/v2"
)

type AdjacencyList struct {
	List      []map[uint32]Node
	VertCount uint32
	EdgeCount uint32
}

func (al *AdjacencyList) Vertices() uint32 {
	return al.VertCount
}

func (al *AdjacencyList) Edges() uint32 {
	return al.EdgeCount
}

func (al *AdjacencyList) Data() any {
	return al.List
}

func (al *AdjacencyList) Kind() GrapType {
	return LIST
}

func createRandomAdjacencyList(vertices, edges uint32) (*AdjacencyList, error) {
	log.Println("Creating: AdjacencyList")

	data := make([]map[uint32]Node, vertices)

	for i := range vertices {
		data[i] = make(map[uint32]Node, 0)
		data[i][(i+1)%vertices] = Node{
			Visited: false,
			Weight: randF32(rand.IntN(8)),
		}
	}

	remaining := edges - vertices
	for remaining > 0 {
		vert := rand.Uint32() % vertices
		connected := rand.Uint32() % vertices
		if _, ok := data[vert][connected]; ok {
			continue
		}

		data[vert][connected] = Node{
			Visited: false,
			Weight: randF32(rand.IntN(8)),
		}
		remaining -= 1
	}

	return &AdjacencyList{
		List:      data,
		VertCount: vertices,
		EdgeCount: edges,
	}, nil
}
