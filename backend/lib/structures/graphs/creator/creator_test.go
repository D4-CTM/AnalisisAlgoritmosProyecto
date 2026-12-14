package creator

import (
	"backend/lib/structures/graphs/graph"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

var kinds = []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP}

func neighborsOf(t *testing.T, g graph.Graph, i uint32) []uint32 {
	t.Helper()
	seq, _, err := g.UnweightedNeighbors(i, -1)
	if err != nil {
		t.Fatal(err)
	}
	return slices.Sorted(seq)
}

// Checks what every created graph must hold and returns each vertex's degree.
// Exactly `edges` symmetric edges, no self loops, every vertex reachable from #0.
func checkInvariants(t *testing.T, g graph.Graph, kind graph.GraphType, vertices, edges uint32) []int {
	t.Helper()
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	if g.Kind() != kind || g.Vertices() != vertices {
		t.Fatalf("got kind %d with %d vertices, want kind %d with %d", g.Kind(), g.Vertices(), kind, vertices)
	}

	degrees := make([]int, vertices)
	var degreeSum uint32
	for i := range vertices {
		for _, j := range neighborsOf(t, g, i) {
			if j == i {
				t.Fatalf("self loop at #%d", i)
			}
			if !g.HasNeighbor(j, i) {
				t.Fatalf("edge (%d, %d) is not symmetric", i, j)
			}
			degrees[i]++
			degreeSum++
		}
	}
	if degreeSum/2 != edges || g.Edges() != edges {
		t.Fatalf("expected %d edges, got %d (reported %d)", edges, degreeSum/2, g.Edges())
	}

	seen := make([]bool, vertices)
	seen[0] = true
	stack := []uint32{0}
	reached := uint32(1)
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, n := range neighborsOf(t, g, v) {
			if !seen[n] {
				seen[n] = true
				reached++
				stack = append(stack, n)
			}
		}
	}
	if reached != vertices {
		t.Fatalf("graph is disconnected: only %d of %d vertices reachable from #0", reached, vertices)
	}

	return degrees
}

var sizes = []struct {
	name         string
	verts, edges uint32
}{
	{"triangle", 3, 3},
	{"cycle only", 10, 10},
	{"small", 10, 20},
	{"one ear at most", 4, 5},
	{"exactly one word", 64, 100},
	{"multi word", 65, 130},
	{"sparse", 200, 260},
	{"large", 200, 1000},
	{"complete", 30, 30 * 29 / 2},
}

func TestHamiltonian(t *testing.T) {
	for _, kind := range kinds {
		for _, tc := range sizes {
			for range 20 {
				g, err := Hamiltonian(tc.verts, tc.edges, kind)
				if err != nil {
					t.Fatalf("%s kind %d: %v", tc.name, kind, err)
				}
				checkInvariants(t, g, kind, tc.verts, tc.edges)

				for i := range tc.verts {
					if next := (i + 1) % tc.verts; !g.HasNeighbor(i, next) {
						t.Fatalf("%s kind %d: missing cycle edge (%d, %d)", tc.name, kind, i, next)
					}
				}
			}
		}
	}
}

func TestRandomMinDegree(t *testing.T) {
	for _, kind := range kinds {
		for _, tc := range sizes {
			for range 50 {
				g, err := Random(tc.verts, tc.edges, kind)
				if err != nil {
					t.Fatalf("%s kind %d: %v", tc.name, kind, err)
				}

				for v, d := range checkInvariants(t, g, kind, tc.verts, tc.edges) {
					if d < 2 {
						t.Fatalf("%s kind %d: vertex #%d has %d edges, want >= 2", tc.name, kind, v, d)
					}
				}
			}
		}
	}
}

// With `edges == vertices` the only connected graph with every degree >= 2 is a single cycle.
func TestRandomFewestEdgesIsCycle(t *testing.T) {
	for range 50 {
		g, err := Random(12, 12, graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}

		for v, d := range checkInvariants(t, g, graph.BIT_MAP, 12, 12) {
			if d != 2 {
				t.Fatalf("vertex #%d has %d edges, want exactly 2", v, d)
			}
		}
	}
}

// The labels are shuffled, so the structure isn't tied to the vertex order like Hamiltonian's cycle is.
func TestRandomIsNotLabelOrdered(t *testing.T) {
	for range 20 {
		g, err := Random(30, 30, graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}

		for i := range uint32(30) {
			if !g.HasNeighbor(i, (i+1)%30) {
				return
			}
		}
	}

	t.Fatal("Random always built the cycle 0 -> 1 -> ... -> n-1")
}

func TestCreateValidation(t *testing.T) {
	cases := []struct {
		name         string
		verts, edges uint32
		kind         graph.GraphType
	}{
		{"zero vertices", 0, 0, graph.LIST},
		{"two vertices", 2, 1, graph.LIST},
		{"too few edges", 10, 9, graph.MATRIX},
		{"too many edges", 5, 11, graph.BIT_MAP},
		{"invalid kind", 5, 5, 7},
	}

	for strategy, create := range creators {
		for _, tc := range cases {
			if _, err := create(global, tc.verts, tc.edges, tc.kind); err == nil {
				t.Errorf("%s %s: expected error, got nil", strategy, tc.name)
			}
		}
	}
}

func TestGetCreator(t *testing.T) {
	for _, name := range []string{"hamiltonian", "nonHamiltonian", "random"} {
		if _, err := GetCreator(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}

	for _, name := range []string{"", "Random", "dfs", "hamiltonian/"} {
		if _, err := GetCreator(name); err == nil {
			t.Errorf("%q: expected an error", name)
		}
	}
}

func TestKindByDensity(t *testing.T) {
	cases := []struct {
		verts, edges uint32
		dfm          float32
		want         graph.GraphType
	}{
		{20, 40, 0, graph.MATRIX},
		{20, 40, 1, graph.LIST},
		{20, 190, 0.5, graph.MATRIX},
		{20, 20, 0.5, graph.LIST},
	}

	for _, tc := range cases {
		if got, err := KindByDensity(tc.verts, tc.edges, tc.dfm); err != nil || got != tc.want {
			t.Errorf("(%d, %d, %f): got %d, %v; want %d", tc.verts, tc.edges, tc.dfm, got, err, tc.want)
		}
	}

	if _, err := KindByDensity(20, 40, -1); err == nil {
		t.Error("negative dfm: expected an error")
	}
	if _, err := KindByDensity(1, 0, 0); err == nil {
		t.Error("one vertex: expected an error")
	}
}

// The same seed gives the same graph, edge weights included; another seed gives another one.
func TestSeededCreators(t *testing.T) {
	seeded := map[string]func(r *rand.Rand, vertices, edges uint32, kind graph.GraphType) (graph.Graph, error){
		"random":         RandomWith,
		"hamiltonian":    HamiltonianWith,
		"nonHamiltonian": NonHamiltonianWith,
	}

	for name, create := range seeded {
		for _, kind := range kinds {
			build := func(seed uint64) any {
				g, err := create(rand.New(rand.NewPCG(seed, 0)), 20, 35, kind)
				if err != nil {
					t.Fatal(err)
				}
				return g.Data()
			}

			if !reflect.DeepEqual(build(1), build(1)) {
				t.Errorf("%s (kind %d): seed 1 built two different graphs", name, kind)
			}
			if reflect.DeepEqual(build(1), build(2)) {
				t.Errorf("%s (kind %d): seeds 1 and 2 built the same graph", name, kind)
			}
		}
	}
}
