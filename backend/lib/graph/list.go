package graph

import (
	"fmt"
	"iter"
	"log"
	"math/rand/v2"
)

type AdjacencyList struct {
	List      []map[uint32]float32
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

func (al *AdjacencyList) Neighboors(idx uint32) (iter.Seq2[uint32, float32], error) {
	if idx >= al.VertCount {
		return nil, fmt.Errorf("Vertex #%d doesn't exist. Current vertex count: %d", idx, al.VertCount)
	}
	m := al.List[idx]
	return func(yield func(uint32, float32) bool) {
		for k, v := range m {
			if !yield(k, v) {
				return
			}
		}
	}, nil
}

func createRandomAdjacencyList(vertices, edges uint32) *AdjacencyList {
	log.Println("Creating: AdjacencyList")

	data := make([]map[uint32]float32, vertices)

	for i := range vertices {
		data[i] = make(map[uint32]float32)
	}

	for i := range vertices {
		next := (i + 1) % vertices
		w := randF32(rand.IntN(8))
		data[i][next] = w
		data[next][i] = w
	}

	remaining := edges - vertices
	for remaining > 0 {
		vert := rand.Uint32N(vertices)
		connected := rand.Uint32N(vertices)

		if vert == connected {
			continue
		}

		if _, ok := data[vert][connected]; ok {
			continue
		}

		weight := randF32(rand.IntN(8))
		data[vert][connected] = weight
		data[connected][vert] = weight
		remaining -= 1
	}

	return &AdjacencyList{
		List:      data,
		VertCount: vertices,
		EdgeCount: edges,
	}
}
