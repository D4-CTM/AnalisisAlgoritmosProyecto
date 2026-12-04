package graph

import (
	"bytes"
	"encoding/json"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func neighborsOf(t *testing.T, g Graph, i uint32) map[uint32]float32 {
	t.Helper()
	seq, _, err := g.WeightedNeighboors(i, -1)
	if err != nil {
		t.Fatal(err)
	}
	return maps.Collect(seq)
}

func unweightedNeighborsOf(t *testing.T, g Graph, i uint32) []uint32 {
	t.Helper()
	seq, _, err := g.UnweightedNeighboors(i, -1)
	if err != nil {
		t.Fatal(err)
	}
	return slices.Sorted(seq)
}

// Builds a test graph of `kind`: the cycle 0 -> 1 -> ... -> n-1 -> 0 plus random edges up to `edges`.
// The creator package can't be used here (it imports this one), and these tests only need some valid graph.
func testGraph(t *testing.T, kind GraphType, vertices, edges uint32) MutableGraph {
	t.Helper()
	g, err := NewEmpty(vertices, kind)
	if err != nil {
		t.Fatal(err)
	}

	for i := range vertices {
		g.AddEdge(i, (i+1)%vertices, rand.Float32()+0.1)
	}
	for g.Edges() < edges {
		g.AddEdge(rand.Uint32N(vertices), rand.Uint32N(vertices), rand.Float32()+0.1)
	}

	return g
}

func TestParseFromJsonRoundTrip(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
		kind         GraphType
	}{
		{"sparse list", 10, 20, LIST},
		{"dense list", 10, 40, LIST},
		{"sparse matrix", 10, 20, MATRIX},
		{"dense matrix", 10, 40, MATRIX},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := testGraph(t, tc.kind, tc.verts, tc.edges)

			raw, err := json.Marshal(g.Data())
			if err != nil {
				t.Fatal(err)
			}

			parsed, err := ParseFromJson(bytes.NewReader(raw), g.Kind())
			if err != nil {
				t.Fatal(err)
			}

			if parsed.Kind() != g.Kind() || parsed.Vertices() != g.Vertices() || parsed.Edges() != g.Edges() {
				t.Fatalf("mismatch: kind %d/%d verts %d/%d edges %d/%d",
					parsed.Kind(), g.Kind(), parsed.Vertices(), g.Vertices(), parsed.Edges(), g.Edges())
			}

			for i := range g.Vertices() {
				if !maps.Equal(neighborsOf(t, g, i), neighborsOf(t, parsed, i)) {
					t.Fatalf("neighbors differ at vertex #%d", i)
				}
			}
		})
	}
}

func TestParseFromJsonErrors(t *testing.T) {
	cases := []struct {
		name  string
		data  string
		gType GraphType
	}{
		{"invalid type", `[]`, 7},
		{"empty matrix", `[]`, MATRIX},
		{"non-square matrix", `[0,1,1]`, MATRIX},
		{"asymmetric matrix", `[0,1,2,0]`, MATRIX},
		{"matrix self loop", `[1,0,0,0]`, MATRIX},
		{"bad json", `{`, MATRIX},
		{"empty list", `[]`, LIST},
		{"list out of range", `[{"5":1},{}]`, LIST},
		{"list self loop", `[{"0":1}]`, LIST},
		{"asymmetric list", `[{"1":1},{}]`, LIST},
		{"zero weight", `[{"1":0},{"0":0}]`, LIST},
		{"non-numeric key", `[{"a":1}]`, LIST},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseFromJson(strings.NewReader(tc.data), tc.gType); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestNewEmptyAndAddEdge(t *testing.T) {
	for _, kind := range []GraphType{MATRIX, LIST, BIT_MAP} {
		g, err := NewEmpty(70, kind)
		if err != nil {
			t.Fatal(err)
		}
		if g.Kind() != kind || g.Vertices() != 70 || g.Edges() != 0 {
			t.Fatalf("kind %d: got kind %d verts %d edges %d", kind, g.Kind(), g.Vertices(), g.Edges())
		}
		if err := g.Validate(); err != nil {
			t.Fatal(err)
		}

		// 0-69 crosses the bitmap word boundary.
		if !g.AddEdge(0, 69, 2.5) || !g.AddEdge(3, 4, 1) {
			t.Fatalf("kind %d: valid edges were rejected", kind)
		}
		if g.AddEdge(69, 0, 1) || g.AddEdge(5, 5, 1) || g.AddEdge(0, 70, 1) || g.AddEdge(70, 0, 1) {
			t.Fatalf("kind %d: accepted a duplicate, self loop or out of range edge", kind)
		}
		if g.Weighted() && g.AddEdge(1, 2, 0) {
			t.Fatalf("kind %d: accepted a zero weight", kind)
		}

		if g.Edges() != 2 || !g.HasNeighboor(69, 0) || !g.HasNeighboor(4, 3) || g.HasNeighboor(1, 2) {
			t.Fatalf("kind %d: wrong edges after AddEdge (count %d)", kind, g.Edges())
		}
		if g.Weighted() && neighborsOf(t, g, 69)[0] != 2.5 {
			t.Fatalf("kind %d: weight not stored", kind)
		}
	}

	if _, err := NewEmpty(5, 7); err == nil {
		t.Fatal("expected error for invalid kind")
	}
}
