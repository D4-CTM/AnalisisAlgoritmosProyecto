package graph

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Checks the structural invariants every BitMapGraph must hold.
func checkBitMapInvariants(t *testing.T, g *BitMapGraph, edges uint32) {
	t.Helper()
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}

	var degreeSum uint32
	for i := range g.Vertices() {
		if g.HasNeighboor(i, i) {
			t.Fatalf("self loop at #%d", i)
		}
		for _, j := range unweightedNeighborsOf(t, g, i) {
			if !g.HasNeighboor(j, i) {
				t.Fatalf("edge (%d, %d) is not symmetric", i, j)
			}
			degreeSum++
		}
	}

	if degreeSum/2 != edges || g.Edges() != edges {
		t.Fatalf("expected %d edges, got %d (reported %d)", edges, degreeSum/2, g.Edges())
	}
}

func TestBitMapNeighboors(t *testing.T) {
	// Vertex 0 connected to 1, 63, 64 and 99: crosses the word boundary.
	g := &BitMapGraph{VertCount: 100, BitMap: make([]uint64, 100*2)}
	for _, j := range []uint32{1, 63, 64, 99} {
		setBitMapEdge(g.BitMap, 2, 0, j)
	}

	want := []uint32{1, 63, 64, 99}
	if got := unweightedNeighborsOf(t, g, 0); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	if _, _, err := g.UnweightedNeighboors(0, 4); err == nil {
		t.Fatal("expected error when degree <= req")
	}
	if _, _, err := g.UnweightedNeighboors(0, 3); err != nil {
		t.Fatal(err)
	}
	if _, _, err := g.UnweightedNeighboors(100, -1); err == nil {
		t.Fatal("expected error for out of range vertex")
	}

	if _, _, err := g.WeightedNeighboors(0, -1); err == nil {
		t.Fatal("WeightedNeighboors should fail on a BitMapGraph")
	}

	if !g.HasNeighboor(64, 0) || g.HasNeighboor(0, 2) || g.HasNeighboor(0, 100) || g.HasNeighboor(100, 0) {
		t.Fatal("HasNeighboor returned a wrong result")
	}

	// Early break must stop the iterator.
	seq, _, _ := g.UnweightedNeighboors(0, -1)
	count := 0
	for range seq {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("iterator didn't stop on break: %d yields", count)
	}
}

func TestBitMapVertices(t *testing.T) {
	for v := uint32(1); v <= 300; v++ {
		got, ok := bitMapVertices(int(v * rowWords(v)))
		if !ok || got != v {
			t.Fatalf("v=%d: got %d (ok=%v)", v, got, ok)
		}
	}

	// 65 vertices need 130 words; 129 and 131 aren't valid lengths.
	for _, words := range []int{129, 131} {
		if _, ok := bitMapVertices(words); ok {
			t.Fatalf("length %d should be invalid", words)
		}
	}
}

func TestBitMapParseRoundTrip(t *testing.T) {
	for _, verts := range []uint32{5, 64, 65, 150} {
		g := testGraph(t, BIT_MAP, verts, verts*2)

		raw, err := json.Marshal(g.Data())
		if err != nil {
			t.Fatal(err)
		}

		parsed, err := ParseFromJson(bytes.NewReader(raw), g.Kind())
		if err != nil {
			t.Fatal(err)
		}

		if parsed.Kind() != BIT_MAP || parsed.Vertices() != g.Vertices() || parsed.Edges() != g.Edges() {
			t.Fatalf("mismatch: kind %d verts %d/%d edges %d/%d",
				parsed.Kind(), parsed.Vertices(), g.Vertices(), parsed.Edges(), g.Edges())
		}

		for i := range g.Vertices() {
			if !slices.Equal(unweightedNeighborsOf(t, g, i), unweightedNeighborsOf(t, parsed, i)) {
				t.Fatalf("neighbors differ at vertex #%d", i)
			}
		}
	}
}

func TestBitMapParseErrors(t *testing.T) {
	cases := []struct {
		name string
		data string
	}{
		{"empty", `[]`},
		{"bad json", `{`},
		{"negative", `[-1]`},
		{"invalid length", "[" + strings.Repeat("0,", 64) + "0]"},
		{"self loop", `[1]`},
		{"asymmetric", `[2,0]`},
		{"out of range bit", `[4,0]`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseFromJson(strings.NewReader(tc.data), BIT_MAP); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestToBitMap(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
		kind         GraphType
	}{
		{"from list", 100, 300, LIST},
		{"from matrix", 70, 1500, MATRIX},
		{"from small matrix", 5, 7, MATRIX},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := testGraph(t, tc.kind, tc.verts, tc.edges)

			bmg, err := ToBitMap(g)
			if err != nil {
				t.Fatal(err)
			}
			checkBitMapInvariants(t, bmg, tc.edges)

			for i := range g.Vertices() {
				for j := range g.Vertices() {
					if g.HasNeighboor(i, j) != bmg.HasNeighboor(i, j) {
						t.Fatalf("connection (%d, %d) differs", i, j)
					}
				}
			}

			if same, _ := ToBitMap(bmg); same != bmg {
				t.Fatal("converting a BitMapGraph should return it unchanged")
			}
		})
	}
}

func TestParseGraphType(t *testing.T) {
	for s, want := range map[string]GraphType{"matrix": MATRIX, "list": LIST, "bitmap": BIT_MAP} {
		if got, err := ParseGraphType(s); err != nil || got != want {
			t.Fatalf("%q: got %d, %v", s, got, err)
		}
	}

	for _, s := range []string{"", "Matrix", "bit_map", "2"} {
		if _, err := ParseGraphType(s); err == nil {
			t.Fatalf("%q: expected error", s)
		}
	}
}
