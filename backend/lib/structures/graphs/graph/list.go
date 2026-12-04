package graph

import (
	"encoding/json"
	"fmt"
	"iter"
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

func (al *AdjacencyList) Kind() GraphType {
	return LIST
}

func (al *AdjacencyList) HasNeighboor(src uint32, target uint32) bool {
	if src >= al.VertCount || target >= al.VertCount {
		return false
	}

	_, ok := al.List[src][target]
	return ok
}

func (al *AdjacencyList) Weighted() bool {
	return true
}

func (al *AdjacencyList) Validate() error {
	if uint64(len(al.List)) != uint64(al.VertCount) {
		return fmt.Errorf("The adjacency list has %d entries, expected %d vertices", len(al.List), al.VertCount)
	}

	return nil
}

func parseAdjacencyList(dec *json.Decoder) (*AdjacencyList, error) {
	var l []map[uint32]float32
	if err := dec.Decode(&l); err != nil {
		return nil, fmt.Errorf("Invalid adjacency list JSON: %w", err)
	}

	v := uint32(len(l))
	if v == 0 {
		return nil, fmt.Errorf("The graph should have at least 1 vertex")
	}

	for i := range l {
		if l[i] == nil {
			l[i] = make(map[uint32]float32)
		}
	}

	var total uint32
	for i := range v {
		for j, w := range l[i] {
			if j >= v {
				return nil, fmt.Errorf("Vertex #%d references non-existent vertex #%d", i, j)
			}

			if j == i {
				return nil, fmt.Errorf("Self loops are not allowed: vertex #%d", i)
			}

			if w <= 0 {
				return nil, fmt.Errorf("Weight must be greater than 0 at (%d, %d): %f", i, j, w)
			}

			if back, ok := l[j][i]; !ok || back != w {
				return nil, fmt.Errorf("The adjacency list is not symmetric at (%d, %d)", i, j)
			}
		}
		total += uint32(len(l[i]))
	}

	return &AdjacencyList{
		List:      l,
		VertCount: v,
		EdgeCount: total / 2,
	}, nil
}

func (al *AdjacencyList) UnweightedNeighboors(idx uint32, req int) (iter.Seq[uint32], uint32, error) {
	seq, count, err := al.WeightedNeighboors(idx, req)
	if err != nil {
		return nil, 0, err
	}

	return keysOf(seq), count, nil
}

func (al *AdjacencyList) WeightedNeighboors(idx uint32, req int) (iter.Seq2[uint32, float32], uint32, error) {
	if idx >= al.VertCount {
		return nil, 0, fmt.Errorf("Vertex #%d doesn't exist. Current vertex count: %d", idx, al.VertCount)
	}
	m := al.List[idx]
	
	if len(m) <= req {
		return nil, 0, fmt.Errorf("Vertex #%d needs more than %d edges", idx, req)
	}

	return func(yield func(uint32, float32) bool) {
		for k, v := range m {
			if !yield(k, v) {
				return
			}
		}
	}, uint32(len(m)), nil
}

func newEmptyAdjacencyList(vertices uint32) *AdjacencyList {
	data := make([]map[uint32]float32, vertices)
	for i := range data {
		data[i] = make(map[uint32]float32)
	}

	return &AdjacencyList{List: data, VertCount: vertices}
}

func (al *AdjacencyList) AddEdge(a, b uint32, w float32) bool {
	if a == b || a >= al.VertCount || b >= al.VertCount || w <= 0 {
		return false
	}

	if _, ok := al.List[a][b]; ok {
		return false
	}

	al.List[a][b] = w
	al.List[b][a] = w
	al.EdgeCount++
	return true
}
