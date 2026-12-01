package graph

import (
	"encoding/json"
	"fmt"
	"iter"
	"log"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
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

func (al *AdjacencyList) ToMermaid() (string, error) {
	v := al.VertCount
	if uint64(len(al.List)) != uint64(v) {
		return "", fmt.Errorf("The adjacency list has %d entries, expected %d vertices", len(al.List), v)
	}

	var b strings.Builder
	if err := writeMermaidHeader(&b, v); err != nil {
		return "", err
	}

	for i, neighbors := range al.List {
		// Sorted so the output is deterministic (map iteration order is random).
		for _, j := range slices.Sorted(maps.Keys(neighbors)) {
			if j >= v {
				return "", fmt.Errorf("Vertex #%d references non-existent vertex #%d", i, j)
			}

			// Each undirected edge is stored twice; emit it once.
			if j > uint32(i) {
				if err := writeMermaidEdge(&b, uint32(i), j, neighbors[j]); err != nil {
					return "", err
				}
			}
		}
	}

	return b.String(), nil
}

func (al *AdjacencyList) ToDot() (string, error) {
	v := al.VertCount
	if uint64(len(al.List)) != uint64(v) {
		return "", fmt.Errorf("The adjacency list has %d entries, expected %d vertices", len(al.List), v)
	}

	var b strings.Builder
	if err := writeDotHeader(&b, v); err != nil {
		return "", err
	}

	for i, neighbors := range al.List {
		// Sorted so the output is deterministic (map iteration order is random).
		for _, j := range slices.Sorted(maps.Keys(neighbors)) {
			if j >= v {
				return "", fmt.Errorf("Vertex #%d references non-existent vertex #%d", i, j)
			}

			// Each undirected edge is stored twice; emit it once.
			if j > uint32(i) {
				if err := writeDotEdge(&b, uint32(i), j, neighbors[j]); err != nil {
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

func (al *AdjacencyList) UnweightedNeighboors(idx uint32, req int) (iter.Seq[uint32], error) {
	seq, err := al.WeightedNeighboors(idx, req)
	if err != nil {
		return nil, err
	}

	return keysOf(seq), nil
}

func (al *AdjacencyList) WeightedNeighboors(idx uint32, req int) (iter.Seq2[uint32, float32], error) {
	if idx >= al.VertCount {
		return nil, fmt.Errorf("Vertex #%d doesn't exist. Current vertex count: %d", idx, al.VertCount)
	}
	m := al.List[idx]

	if len(m) <= req {
		return nil, fmt.Errorf("Vertex #%d needs more than %d edges", idx, req)
	}

	return func(yield func(uint32, float32) bool) {
		for k, v := range m {
			if !yield(k, v) {
				return
			}
		}
	}, nil
}

func createHamiltonianAdjacencyList(vertices, edges uint32) *AdjacencyList {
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

	fillRandomListEdges(data, edges-vertices)

	return &AdjacencyList{
		List:      data,
		VertCount: vertices,
		EdgeCount: edges,
	}
}

func createRandomAdjacencyList(vertices, edges uint32) *AdjacencyList {
	log.Println("Creating: AdjacencyList")

	data := make([]map[uint32]float32, vertices)
	for i := range vertices {
		data[i] = make(map[uint32]float32)
	}

	treeEdges := spanningTreeEdges(vertices)
	for _, p := range treeEdges {
		w := randF32(rand.IntN(8))
		data[p[0]][p[1]] = w
		data[p[1]][p[0]] = w
	}

	fillRandomListEdges(data, edges-uint32(len(treeEdges)))

	return &AdjacencyList{
		List:      data,
		VertCount: vertices,
		EdgeCount: edges,
	}
}

// Adds `remaining` new random edges between distinct, not yet connected vertices.
func fillRandomListEdges(data []map[uint32]float32, remaining uint32) {
	vertices := uint32(len(data))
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
}
