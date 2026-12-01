package graph

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func createHamiltonianBitMap(vertices, edges uint32) (*BitMapGraph, error) {
	g, err := CreateHamiltonianGraphOfKind(vertices, edges, BIT_MAP)
	if err != nil {
		return nil, err
	}
	return g.(*BitMapGraph), nil
}

func createRandomBitMap(vertices, edges uint32) (*BitMapGraph, error) {
	g, err := CreateRandomGraphOfKind(vertices, edges, BIT_MAP)
	if err != nil {
		return nil, err
	}
	return g.(*BitMapGraph), nil
}

// Checks the structural invariants every BitMapGraph must hold.
func checkBitMapInvariants(t *testing.T, g *BitMapGraph, edges uint32) {
	t.Helper()
	if err := g.checkSize(); err != nil {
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

func TestCreateHamiltonianBitMapGraph(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
	}{
		{"cycle only", 3, 3},
		{"small", 10, 20},
		{"exactly one word", 64, 100},
		{"multi word", 65, 130},
		{"large", 200, 1000},
		{"complete", 70, 70 * 69 / 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for range 20 {
				g, err := createHamiltonianBitMap(tc.verts, tc.edges)
				if err != nil {
					t.Fatal(err)
				}
				checkBitMapInvariants(t, g, tc.edges)

				// The generator places the cycle 0 -> 1 -> ... -> n-1 -> 0.
				for i := range tc.verts {
					if next := (i + 1) % tc.verts; !g.HasNeighboor(i, next) {
						t.Fatalf("missing cycle edge (%d, %d)", i, next)
					}
				}
			}
		})
	}
}

func TestCreateRandomBitMapGraphConnected(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
	}{
		{"two vertices", 2, 1},
		{"tree", 10, 9},
		{"multi word tree", 130, 129},
		{"sparse", 100, 150},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for range 50 {
				g, err := createRandomBitMap(tc.verts, tc.edges)
				if err != nil {
					t.Fatal(err)
				}
				checkBitMapInvariants(t, g, tc.edges)

				if got := reachableFromZero(t, g); got != tc.verts {
					t.Fatalf("graph is disconnected: only %d of %d vertices reachable from #0", got, tc.verts)
				}
			}
		})
	}
}

func TestCreateBitMapGraphValidation(t *testing.T) {
	cases := []struct {
		name   string
		create func(uint32, uint32) (*BitMapGraph, error)
		verts  uint32
		edges  uint32
	}{
		{"hamiltonian two vertices", createHamiltonianBitMap, 2, 1},
		{"hamiltonian too few edges", createHamiltonianBitMap, 10, 9},
		{"hamiltonian too many edges", createHamiltonianBitMap, 5, 11},
		{"random zero vertices", createRandomBitMap, 0, 0},
		{"random one vertex", createRandomBitMap, 1, 0},
		{"random too few edges", createRandomBitMap, 11, 9},
		{"random too many edges", createRandomBitMap, 5, 11},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.create(tc.verts, tc.edges); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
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

	if _, err := g.UnweightedNeighboors(0, 4); err == nil {
		t.Fatal("expected error when degree <= req")
	}
	if _, err := g.UnweightedNeighboors(0, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := g.UnweightedNeighboors(100, -1); err == nil {
		t.Fatal("expected error for out of range vertex")
	}

	if _, err := g.WeightedNeighboors(0, -1); err == nil {
		t.Fatal("WeightedNeighboors should fail on a BitMapGraph")
	}

	if !g.HasNeighboor(64, 0) || g.HasNeighboor(0, 2) || g.HasNeighboor(0, 100) || g.HasNeighboor(100, 0) {
		t.Fatal("HasNeighboor returned a wrong result")
	}

	// Early break must stop the iterator.
	seq, _ := g.UnweightedNeighboors(0, -1)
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
		g, err := createHamiltonianBitMap(verts, verts*2)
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

func TestBitMapToMermaidAndDot(t *testing.T) {
	// Triangle 0-1-2 plus isolated vertex 3.
	g, err := ParseFromJson(strings.NewReader(`[6,5,3,0]`), BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	wantMermaid := "graph LR\n" +
		"    n0((0))\n    n1((1))\n    n2((2))\n    n3((3))\n" +
		"    n0 --- n1\n" +
		"    n0 --- n2\n" +
		"    n1 --- n2\n"
	if got, err := g.ToMermaid(); err != nil || got != wantMermaid {
		t.Fatalf("mermaid err=%v got:\n%s\nwant:\n%s", err, got, wantMermaid)
	}

	wantDot := "graph G {\n    node [shape=circle];\n" +
		"    n0 [label=\"0\"];\n    n1 [label=\"1\"];\n    n2 [label=\"2\"];\n    n3 [label=\"3\"];\n" +
		"    n0 -- n1;\n" +
		"    n0 -- n2;\n" +
		"    n1 -- n2;\n" +
		"}\n"
	if got, err := g.ToDot(); err != nil || got != wantDot {
		t.Fatalf("dot err=%v got:\n%s\nwant:\n%s", err, got, wantDot)
	}

	bad := &BitMapGraph{VertCount: 65, BitMap: make([]uint64, 65)}
	if _, err := bad.ToMermaid(); err == nil {
		t.Fatal("ToMermaid: expected error for wrong-sized bitmap")
	}
	if _, err := bad.ToDot(); err == nil {
		t.Fatal("ToDot: expected error for wrong-sized bitmap")
	}
}

func TestToBitMap(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
		dfm          float32
	}{
		{"from list", 100, 300, 1},
		{"from matrix", 70, 1500, 0},
		{"from small matrix", 5, 7, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := CreateHamiltonianGraph(tc.verts, tc.edges, tc.dfm)
			if err != nil {
				t.Fatal(err)
			}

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

func TestCreateGraphOfKind(t *testing.T) {
	creators := []struct {
		name   string
		create func(uint32, uint32, GraphType) (Graph, error)
	}{
		{"hamiltonian", CreateHamiltonianGraphOfKind},
		{"random", CreateRandomGraphOfKind},
	}

	for _, c := range creators {
		for _, kind := range []GraphType{MATRIX, LIST, BIT_MAP} {
			// A sparse graph would pick a list and a dense one a matrix; the kind must win regardless.
			for _, edges := range []uint32{20, 180} {
				g, err := c.create(20, edges, kind)
				if err != nil {
					t.Fatal(err)
				}
				if g.Kind() != kind || g.Vertices() != 20 || g.Edges() != edges {
					t.Fatalf("%s: got kind %d verts %d edges %d, want kind %d verts 20 edges %d",
						c.name, g.Kind(), g.Vertices(), g.Edges(), kind, edges)
				}
				if got := reachableFromZero(t, g); got != 20 {
					t.Fatalf("%s kind %d: only %d of 20 vertices reachable", c.name, kind, got)
				}
			}
		}

		if _, err := c.create(20, 20, 7); err == nil {
			t.Fatalf("%s: expected error for invalid kind", c.name)
		}
		if _, err := c.create(5, 11, MATRIX); err == nil {
			t.Fatalf("%s: expected error for too many edges", c.name)
		}
	}

	// The density-based constructors never build a bitmap.
	for _, dfm := range []float32{0, 1} {
		if g, _ := CreateHamiltonianGraph(20, 40, dfm); g.Kind() == BIT_MAP {
			t.Fatal("CreateHamiltonianGraph built a bitmap")
		}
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
