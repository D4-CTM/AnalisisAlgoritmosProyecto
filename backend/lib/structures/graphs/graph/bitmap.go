package graph

import (
	"encoding/json"
	"fmt"
	"iter"
	"log"
	"math/bits"
	"math/rand/v2"
	"strings"
)

// Optimization which ignores weights and simply stores the connections.
//
// BitMap is a flat, row-major bitset: vertex `i` owns the `rowWords(VertCount)` words starting at
// `i * rowWords(VertCount)`, and bit `j` of that row is set when `i` and `j` are connected.
// Weights are not stored: WeightedNeighboors always fails and ToMermaid/ToDot write edges without labels.
//
// The only size limit is memory: the bitmap takes v * ceil(v/64) * 8 bytes, roughly v²/8
// (10k vertices ≈ 12.5 MB, 100k vertices ≈ 1.25 GB).
type BitMapGraph struct {
	VertCount, EdgeCount uint32
	BitMap               []uint64
}

// Amount of uint64 words needed to store one row of `vertices` bits.
func rowWords(vertices uint32) uint32 {
	return (vertices + 63) / 64
}

func (bmg *BitMapGraph) Vertices() uint32 {
	return bmg.VertCount
}

func (bmg *BitMapGraph) Edges() uint32 {
	return bmg.EdgeCount
}

func (bmg *BitMapGraph) Data() any {
	return bmg.BitMap
}

func (bmg *BitMapGraph) Kind() GraphType {
	return BIT_MAP
}

// Returns the words that make up vertex `idx`'s row. `idx` must be in range.
func (bmg *BitMapGraph) row(idx uint32) []uint64 {
	w := uint64(rowWords(bmg.VertCount))
	return bmg.BitMap[uint64(idx)*w : (uint64(idx)+1)*w]
}

func (bmg *BitMapGraph) HasNeighboor(src uint32, target uint32) bool {
	if src >= bmg.VertCount || target >= bmg.VertCount {
		return false
	}

	return bmg.row(src)[target/64]&(1<<(target%64)) != 0
}

func (bmg *BitMapGraph) WeightedNeighboors(uint32, int) (iter.Seq2[uint32, float32], error) {
	return nil, fmt.Errorf("BitMapGraph doesn't store weights, use UnweightedNeighboors")
}

func (bmg *BitMapGraph) UnweightedNeighboors(idx uint32, req int) (iter.Seq[uint32], error) {
	if idx >= bmg.VertCount {
		return nil, fmt.Errorf("Vertex #%d doesn't exist. Current vertex count: %d", idx, bmg.VertCount)
	}
	row := bmg.row(idx)

	edges := 0
	for _, word := range row {
		edges += bits.OnesCount64(word)
	}

	if edges <= req {
		return nil, fmt.Errorf("Vertex #%d needs more than %d edges", idx, req)
	}

	return func(yield func(uint32) bool) {
		for w, word := range row {
			for word != 0 {
				bit := uint32(bits.TrailingZeros64(word))
				if !yield(uint32(w)*64 + bit) {
					return
				}
				word &= word - 1 // clear the lowest set bit
			}
		}
	}, nil
}

// Validates that BitMap's length matches VertCount.
func (bmg *BitMapGraph) checkSize() error {
	want := uint64(bmg.VertCount) * uint64(rowWords(bmg.VertCount))
	if uint64(len(bmg.BitMap)) != want {
		return fmt.Errorf("The bitmap has %d words, expected %d for %d vertices", len(bmg.BitMap), want, bmg.VertCount)
	}

	return nil
}

// Calls `emit` once per undirected edge (i < j), in ascending order.
func (bmg *BitMapGraph) upperEdges(emit func(i, j uint32) error) error {
	for i := range bmg.VertCount {
		for j := range bmg.neighbors(i) {
			if j > i {
				if err := emit(i, j); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// Same as UnweightedNeighboors without the degree check. `idx` must be in range.
func (bmg *BitMapGraph) neighbors(idx uint32) iter.Seq[uint32] {
	seq, _ := bmg.UnweightedNeighboors(idx, -1)
	return seq
}

func (bmg *BitMapGraph) ToMermaid() (string, error) {
	if err := bmg.checkSize(); err != nil {
		return "", err
	}

	var b strings.Builder
	if err := writeMermaidHeader(&b, bmg.VertCount); err != nil {
		return "", err
	}

	if err := bmg.upperEdges(func(i, j uint32) error { return writeMermaidUnweightedEdge(&b, i, j) }); err != nil {
		return "", err
	}

	return b.String(), nil
}

func (bmg *BitMapGraph) ToDot() (string, error) {
	if err := bmg.checkSize(); err != nil {
		return "", err
	}

	var b strings.Builder
	if err := writeDotHeader(&b, bmg.VertCount); err != nil {
		return "", err
	}

	if err := bmg.upperEdges(func(i, j uint32) error { return writeDotUnweightedEdge(&b, i, j) }); err != nil {
		return "", err
	}

	if err := writeDotFooter(&b); err != nil {
		return "", err
	}

	return b.String(), nil
}

// Recovers the vertex count from the bitmap length. `v * rowWords(v)` is strictly increasing in `v`,
// so at most one `v` matches.
func bitMapVertices(words int) (uint32, bool) {
	for w := 1; (w-1)*64*w < words; w++ {
		if words%w != 0 {
			continue
		}

		v := words / w
		if v > (w-1)*64 && v <= w*64 {
			return uint32(v), true
		}
	}

	return 0, false
}

func parseBitMap(dec *json.Decoder) (*BitMapGraph, error) {
	var m []uint64
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("Invalid bitmap JSON: %w", err)
	}

	if len(m) == 0 {
		return nil, fmt.Errorf("The graph should have at least 1 vertex")
	}

	v, ok := bitMapVertices(len(m))
	if !ok {
		return nil, fmt.Errorf("The bitmap length %d doesn't match any vertex count", len(m))
	}

	g := &BitMapGraph{VertCount: v, BitMap: m}
	w := rowWords(v)

	// Bits past the last vertex in each row must be clear.
	if tail := v % 64; tail != 0 {
		for i := range v {
			if m[(uint64(i)+1)*uint64(w)-1]>>tail != 0 {
				return nil, fmt.Errorf("Vertex #%d references non-existent vertices", i)
			}
		}
	}

	var total uint32
	for i := range v {
		if g.HasNeighboor(i, i) {
			return nil, fmt.Errorf("Self loops are not allowed: vertex #%d", i)
		}

		for j := range g.neighbors(i) {
			if !g.HasNeighboor(j, i) {
				return nil, fmt.Errorf("The bitmap is not symmetric at (%d, %d)", i, j)
			}
			total++
		}
	}
	g.EdgeCount = total / 2

	return g, nil
}

// Sets the undirected edge (a, b) in a flat bitmap with `w` words per row.
func setBitMapEdge(data []uint64, w, a, b uint32) {
	data[uint64(a)*uint64(w)+uint64(b/64)] |= 1 << (b % 64)
	data[uint64(b)*uint64(w)+uint64(a/64)] |= 1 << (a % 64)
}

func hasBitMapEdge(data []uint64, w, a, b uint32) bool {
	return data[uint64(a)*uint64(w)+uint64(b/64)]&(1<<(b%64)) != 0
}

func createHamiltonianBitMapGraph(vertices, edges uint32) *BitMapGraph {
	log.Println("Creating: BitMapGraph")

	w := rowWords(vertices)
	data := make([]uint64, uint64(vertices)*uint64(w))

	for i := range vertices {
		setBitMapEdge(data, w, i, (i+1)%vertices)
	}

	fillRandomBitMapEdges(data, vertices, edges-vertices)

	return &BitMapGraph{
		VertCount: vertices,
		EdgeCount: edges,
		BitMap:    data,
	}
}

func createRandomBitMapGraph(vertices, edges uint32) *BitMapGraph {
	log.Println("Creating: BitMapGraph")

	w := rowWords(vertices)
	data := make([]uint64, uint64(vertices)*uint64(w))

	treeEdges := spanningTreeEdges(vertices)
	for _, p := range treeEdges {
		setBitMapEdge(data, w, p[0], p[1])
	}

	fillRandomBitMapEdges(data, vertices, edges-uint32(len(treeEdges)))

	return &BitMapGraph{
		VertCount: vertices,
		EdgeCount: edges,
		BitMap:    data,
	}
}

// Adds `remaining` new random edges between distinct, not yet connected vertices.
func fillRandomBitMapEdges(data []uint64, vertices, remaining uint32) {
	w := rowWords(vertices)
	for remaining > 0 {
		vert := rand.Uint32N(vertices)
		connected := rand.Uint32N(vertices)

		if vert == connected {
			continue
		}

		if hasBitMapEdge(data, w, vert, connected) {
			continue
		}

		setBitMapEdge(data, w, vert, connected)
		remaining -= 1
	}
}

// Builds an unweighted BitMapGraph with the same connections as `g`. Weights are dropped.
// If `g` is already a BitMapGraph it is returned as is.
func ToBitMap(g Graph) (*BitMapGraph, error) {
	if bmg, ok := g.(*BitMapGraph); ok {
		return bmg, nil
	}

	v := g.Vertices()
	w := rowWords(v)
	data := make([]uint64, uint64(v)*uint64(w))

	for i := range v {
		neighbors, err := g.UnweightedNeighboors(i, -1)
		if err != nil {
			return nil, err
		}

		for j := range neighbors {
			if j >= v {
				return nil, fmt.Errorf("Vertex #%d references non-existent vertex #%d", i, j)
			}
			if j == i {
				return nil, fmt.Errorf("Self loops are not allowed: vertex #%d", i)
			}
			setBitMapEdge(data, w, i, j)
		}
	}

	return &BitMapGraph{
		VertCount: v,
		EdgeCount: g.Edges(),
		BitMap:    data,
	}, nil
}
