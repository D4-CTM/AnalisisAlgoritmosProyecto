package graph

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

func neighborsOf(t *testing.T, g Graph, i uint32) map[uint32]float32 {
	t.Helper()
	seq, err := g.WeightedNeighboors(i, -1)
	if err != nil {
		t.Fatal(err)
	}
	return maps.Collect(seq)
}

func unweightedNeighborsOf(t *testing.T, g Graph, i uint32) []uint32 {
	t.Helper()
	seq, err := g.UnweightedNeighboors(i, -1)
	if err != nil {
		t.Fatal(err)
	}
	return slices.Sorted(seq)
}

func TestParseFromJsonRoundTrip(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
		dfm          float32
		create       func(uint32, uint32, float32) (Graph, error)
	}{
		{"hamiltonian list", 10, 20, 1, CreateHamiltonianGraph},
		{"hamiltonian matrix", 10, 40, 0, CreateHamiltonianGraph},
		{"random list", 10, 20, 1, CreateRandomGraph},
		{"random matrix", 10, 40, 0, CreateRandomGraph},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := tc.create(tc.verts, tc.edges, tc.dfm)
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

// Counts how many vertices are reachable from vertex 0.
func reachableFromZero(t *testing.T, g Graph) uint32 {
	t.Helper()
	seen := make([]bool, g.Vertices())
	seen[0] = true
	stack := []uint32{0}
	var count uint32 = 1
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, n := range unweightedNeighborsOf(t, g, v) {
			if !seen[n] {
				seen[n] = true
				count++
				stack = append(stack, n)
			}
		}
	}
	return count
}

func TestCreateRandomGraphConnected(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
		dfm          float32
	}{
		{"tree list", 10, 9, 1},
		{"tree matrix", 11, 10, 0},
		{"two vertices", 2, 1, 0},
		{"complete matrix", 6, 15, 0},
		{"sparse list", 50, 55, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for range 200 {
				g, err := CreateRandomGraph(tc.verts, tc.edges, tc.dfm)
				if err != nil {
					t.Fatal(err)
				}

				if got := reachableFromZero(t, g); got != tc.verts {
					t.Fatalf("graph is disconnected: only %d of %d vertices reachable from #0", got, tc.verts)
				}

				var degreeSum uint32
				for i := range g.Vertices() {
					degreeSum += uint32(len(neighborsOf(t, g, i)))
				}

				if degreeSum/2 != tc.edges || g.Edges() != tc.edges {
					t.Fatalf("expected %d edges, got %d (reported %d)", tc.edges, degreeSum/2, g.Edges())
				}
			}
		})
	}
}

func TestCreateGraphValidation(t *testing.T) {
	cases := []struct {
		name         string
		create       func(uint32, uint32, float32) (Graph, error)
		verts, edges uint32
		dfm          float32
	}{
		{"random one vertex", CreateRandomGraph, 1, 0, 0},
		{"random too few edges", CreateRandomGraph, 11, 9, 0},
		{"random too many edges", CreateRandomGraph, 5, 11, 0},
		{"random negative dfm", CreateRandomGraph, 5, 5, -1},
		{"hamiltonian two vertices", CreateHamiltonianGraph, 2, 1, 0},
		{"hamiltonian too few edges", CreateHamiltonianGraph, 10, 9, 0},
		{"hamiltonian too many edges", CreateHamiltonianGraph, 5, 11, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.create(tc.verts, tc.edges, tc.dfm); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}
