package graph

import (
	"bytes"
	"encoding/json"
	"maps"
	"strings"
	"testing"
)

func neighborsOf(t *testing.T, g Graph, i uint32) map[uint32]float32 {
	t.Helper()
	seq, err := g.Neighboors(i)
	if err != nil {
		t.Fatal(err)
	}
	return maps.Collect(seq)
}

func TestParseFromJsonRoundTrip(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
		dfm          float32
	}{
		{"list", 10, 20, 1},
		{"matrix", 10, 40, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := CreateGraph(tc.verts, tc.edges, tc.dfm)
			if err != nil {
				t.Fatal(err)
			}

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

func TestToMermaid(t *testing.T) {
	// Triangle 0-1-2 plus isolated vertex 3, in both encodings.
	want := "graph LR\n" +
		"    n0((0))\n    n1((1))\n    n2((2))\n    n3((3))\n" +
		"    n0 ---|1.50| n1\n" +
		"    n0 ---|2.00| n2\n" +
		"    n1 ---|0.25| n2\n"

	inputs := []struct {
		name  string
		data  string
		gType GraphType
	}{
		{"matrix", `[0,1.5,2,0, 1.5,0,0.25,0, 2,0.25,0,0, 0,0,0,0]`, MATRIX},
		{"list", `[{"2":2,"1":1.5},{"0":1.5,"2":0.25},{"1":0.25,"0":2},{}]`, LIST},
	}

	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			g, err := ParseFromJson(strings.NewReader(tc.data), tc.gType)
			if err != nil {
				t.Fatal(err)
			}
			got, err := g.ToMermaid()
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestToDot(t *testing.T) {
	// Triangle 0-1-2 plus isolated vertex 3, in both encodings.
	want := "graph G {\n    node [shape=circle];\n" +
		"    n0 [label=\"0\"];\n    n1 [label=\"1\"];\n    n2 [label=\"2\"];\n    n3 [label=\"3\"];\n" +
		"    n0 -- n1 [label=\"1.50\"];\n" +
		"    n0 -- n2 [label=\"2.00\"];\n" +
		"    n1 -- n2 [label=\"0.25\"];\n" +
		"}\n"

	inputs := []struct {
		name  string
		data  string
		gType GraphType
	}{
		{"matrix", `[0,1.5,2,0, 1.5,0,0.25,0, 2,0.25,0,0, 0,0,0,0]`, MATRIX},
		{"list", `[{"2":2,"1":1.5},{"0":1.5,"2":0.25},{"1":0.25,"0":2},{}]`, LIST},
	}

	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			g, err := ParseFromJson(strings.NewReader(tc.data), tc.gType)
			if err != nil {
				t.Fatal(err)
			}
			got, err := g.ToDot()
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestToMermaidInconsistentGraph(t *testing.T) {
	cases := []struct {
		name string
		g    Graph
	}{
		{"matrix wrong size", &AdjacencyMatrix{Matrix: []float32{0, 1, 1}, VertCount: 2}},
		{"list wrong length", &AdjacencyList{List: []map[uint32]float32{{}}, VertCount: 2}},
		{"list out of range neighbor", &AdjacencyList{List: []map[uint32]float32{{5: 1}, {}}, VertCount: 2}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.g.ToMermaid(); err == nil {
				t.Fatal("ToMermaid: expected error, got nil")
			}
			if _, err := tc.g.ToDot(); err == nil {
				t.Fatal("ToDot: expected error, got nil")
			}
		})
	}
}
