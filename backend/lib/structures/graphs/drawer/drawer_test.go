package drawer

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"strings"
	"testing"
)

func TestMermaid(t *testing.T) {
	// Triangle 0-1-2 plus isolated vertex 3, in both encodings.
	want := "graph LR\n" +
		"    n0((0))\n    n1((1))\n    n2((2))\n    n3((3))\n" +
		"    n0 ---|1.50| n1\n" +
		"    n0 ---|2.00| n2\n" +
		"    n1 ---|0.25| n2\n"

	inputs := []struct {
		name  string
		data  string
		gType graph.GraphType
	}{
		{"matrix", `[0,1.5,2,0, 1.5,0,0.25,0, 2,0.25,0,0, 0,0,0,0]`, graph.MATRIX},
		{"list", `[{"2":2,"1":1.5},{"0":1.5,"2":0.25},{"1":0.25,"0":2},{}]`, graph.LIST},
	}

	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			g, err := graph.ParseFromJson(strings.NewReader(tc.data), tc.gType)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Mermaid(g)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestDot(t *testing.T) {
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
		gType graph.GraphType
	}{
		{"matrix", `[0,1.5,2,0, 1.5,0,0.25,0, 2,0.25,0,0, 0,0,0,0]`, graph.MATRIX},
		{"list", `[{"2":2,"1":1.5},{"0":1.5,"2":0.25},{"1":0.25,"0":2},{}]`, graph.LIST},
	}

	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			g, err := graph.ParseFromJson(strings.NewReader(tc.data), tc.gType)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Dot(g)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestInconsistentGraph(t *testing.T) {
	cases := []struct {
		name string
		g    graph.Graph
	}{
		{"matrix wrong size", &graph.AdjacencyMatrix{Matrix: []float32{0, 1, 1}, VertCount: 2}},
		{"list wrong length", &graph.AdjacencyList{List: []map[uint32]float32{{}}, VertCount: 2}},
		{"list out of range neighbor", &graph.AdjacencyList{List: []map[uint32]float32{{5: 1}, {}}, VertCount: 2}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Mermaid(tc.g); err == nil {
				t.Fatal("Mermaid: expected error, got nil")
			}
			if _, err := Dot(tc.g); err == nil {
				t.Fatal("Dot: expected error, got nil")
			}
		})
	}
}

func TestBitMapMermaidAndDot(t *testing.T) {
	// Triangle 0-1-2 plus isolated vertex 3.
	g, err := graph.ParseFromJson(strings.NewReader(`[6,5,3,0]`), graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	wantMermaid := "graph LR\n" +
		"    n0((0))\n    n1((1))\n    n2((2))\n    n3((3))\n" +
		"    n0 --- n1\n" +
		"    n0 --- n2\n" +
		"    n1 --- n2\n"
	if got, err := Mermaid(g); err != nil || got != wantMermaid {
		t.Fatalf("mermaid err=%v got:\n%s\nwant:\n%s", err, got, wantMermaid)
	}

	wantDot := "graph G {\n    node [shape=circle];\n" +
		"    n0 [label=\"0\"];\n    n1 [label=\"1\"];\n    n2 [label=\"2\"];\n    n3 [label=\"3\"];\n" +
		"    n0 -- n1;\n" +
		"    n0 -- n2;\n" +
		"    n1 -- n2;\n" +
		"}\n"
	if got, err := Dot(g); err != nil || got != wantDot {
		t.Fatalf("dot err=%v got:\n%s\nwant:\n%s", err, got, wantDot)
	}

	bad := &graph.BitMapGraph{VertCount: 65, BitMap: make([]uint64, 65)}
	if _, err := Mermaid(bad); err == nil {
		t.Fatal("Mermaid: expected error for wrong-sized bitmap")
	}
	if _, err := Dot(bad); err == nil {
		t.Fatal("Dot: expected error for wrong-sized bitmap")
	}
}

func TestBfsMermaidAndDot(t *testing.T) {
	// Triangle 0-1-2 plus isolated vertex 3, rooted at 0: 0 is the parent of 1 and 2, 1-2 is a cross edge, 3 is unreached.
	g, err := graph.ParseFromJson(strings.NewReader(`[6,5,3,0]`), graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	bt, err := bfs.CreateBfsTree(g, 0, -1, false)
	if err != nil {
		t.Fatal(err)
	}

	wantMermaid := "graph TD\n" +
		"    n0((0))\n    n1((1))\n    n2((2))\n" +
		"    n0 --> n1\n" +
		"    n0 --> n2\n" +
		"    n1 -.- n2\n"
	if got, err := BfsMermaid(bt); err != nil || got != wantMermaid {
		t.Fatalf("mermaid err=%v got:\n%s\nwant:\n%s", err, got, wantMermaid)
	}

	wantDot := "digraph BFS {\n    rankdir=TB;\n    node [shape=circle];\n" +
		"    // Level 0\n    { rank=same; n0; }\n" +
		"    n0 [label=\"0\", style=filled, fillcolor=lightblue];\n" +
		"    // Level 1\n    { rank=same; n1; n2; }\n" +
		"    n1 [label=\"1\"];\n    n2 [label=\"2\"];\n" +
		"    n0 -> n1;\n" +
		"    n0 -> n2;\n" +
		"    n1 -> n2 [dir=none, style=dashed, color=gray, constraint=false];\n" +
		"}\n"
	if got, err := BfsDot(bt); err != nil || got != wantDot {
		t.Fatalf("dot err=%v got:\n%s\nwant:\n%s", err, got, wantDot)
	}
}

func TestGetFormat(t *testing.T) {
	g, err := graph.ParseFromJson(strings.NewReader(`[6,5,3,0]`), graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}
	bt, err := bfs.CreateBfsTree(g, 0, -1, false)
	if err != nil {
		t.Fatal(err)
	}

	// Each name must be wired to the functions that draw that format.
	cases := []struct {
		name, graphPrefix, bfsPrefix, ext string
	}{
		{"mermaid", "graph LR\n", "graph TD\n", "mmd"},
		{"dot", "graph G {\n", "digraph BFS {\n", "dot"},
	}
	if len(cases) != len(formats) {
		t.Fatalf("%d formats registered, %d tested", len(formats), len(cases))
	}

	for _, tc := range cases {
		f, err := GetFormat(tc.name)
		if err != nil {
			t.Fatalf("%q: %v", tc.name, err)
		}
		if f.ContentType == "" || f.Extension != tc.ext {
			t.Fatalf("%q: content type %q, extension %q", tc.name, f.ContentType, f.Extension)
		}

		if out, err := f.Graph(g); err != nil || !strings.HasPrefix(out, tc.graphPrefix) {
			t.Fatalf("%q graph: err=%v got:\n%s", tc.name, err, out)
		}
		if out, err := f.Bfs(bt); err != nil || !strings.HasPrefix(out, tc.bfsPrefix) {
			t.Fatalf("%q bfs: err=%v got:\n%s", tc.name, err, out)
		}
	}

	for _, name := range []string{"", "Mermaid", "png", "dot/"} {
		if _, err := GetFormat(name); err == nil {
			t.Errorf("%q: expected an error", name)
		}
	}
}
