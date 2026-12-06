package decoders

import (
	"backend/lib/structures/graphs/graph"
	"strings"
	"testing"
)

var kinds = []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP}

// Decodes `input` with `format` as every kind and checks it has exactly the edges in `want` (0-based).
func checkDecoded(t *testing.T, format, input string, vertices uint32, want [][2]uint32) {
	t.Helper()
	decode, err := GetDecoder(format)
	if err != nil {
		t.Fatal(err)
	}

	for _, kind := range kinds {
		g, err := decode(strings.NewReader(input), kind)
		if err != nil {
			t.Fatalf("kind %d: %v", kind, err)
		}
		if g.Kind() != kind || g.Vertices() != vertices || g.Edges() != uint32(len(want)) {
			t.Fatalf("kind %d: got kind %d, %d vertices, %d edges, want %d vertices, %d edges",
				kind, g.Kind(), g.Vertices(), g.Edges(), vertices, len(want))
		}
		for _, e := range want {
			if !g.HasNeighboor(e[0], e[1]) || !g.HasNeighboor(e[1], e[0]) {
				t.Fatalf("kind %d: missing edge (%d, %d)", kind, e[0], e[1])
			}
		}
	}
}

func TestGetDecoder(t *testing.T) {
	if _, err := GetDecoder("sparse6"); err == nil {
		t.Fatal("expected error for an unknown decoder")
	}
}

func TestHcp(t *testing.T) {
	input := `NAME : square
COMMENT : a 4-cycle with a chord, an extra blank line and a repeated edge
TYPE : HCP
DIMENSION: 4
EDGE_DATA_FORMAT : EDGE_LIST
EDGE_DATA_SECTION
 1 2
 2 3

 3 4
 4 1
 1 3
 3 1
-1
EOF
`
	checkDecoded(t, "hcp", input, 4, [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 0}, {0, 2}})

	// The section may also end at the end of the input.
	checkDecoded(t, "hcp", "DIMENSION : 3\nEDGE_DATA_SECTION\n1 2\n2 3", 3, [][2]uint32{{0, 1}, {1, 2}})
}

func TestHcpErrors(t *testing.T) {
	cases := map[string]string{
		"no section":       "TYPE : HCP\nDIMENSION : 3\n",
		"no dimension":     "TYPE : HCP\nEDGE_DATA_SECTION\n1 2\n",
		"bad dimension":    "DIMENSION : three\nEDGE_DATA_SECTION\n",
		"wrong type":       "TYPE : TSP\nDIMENSION : 3\nEDGE_DATA_SECTION\n",
		"adjacency format": "DIMENSION : 3\nEDGE_DATA_FORMAT : ADJ_LIST\nEDGE_DATA_SECTION\n",
		"zero vertex":      "DIMENSION : 3\nEDGE_DATA_SECTION\n0 1\n",
		"out of range":     "DIMENSION : 3\nEDGE_DATA_SECTION\n1 4\n",
		"self loop":        "DIMENSION : 3\nEDGE_DATA_SECTION\n2 2\n",
		"half an edge":     "DIMENSION : 3\nEDGE_DATA_SECTION\n1 2\n3\n",
		"not a number":     "DIMENSION : 3\nEDGE_DATA_SECTION\n1 b\n",
	}

	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Hcp(strings.NewReader(input), graph.BIT_MAP); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestGraph6(t *testing.T) {
	// K4.
	checkDecoded(t, "graph6", "C~\n", 4, [][2]uint32{{0, 1}, {0, 2}, {1, 2}, {0, 3}, {1, 3}, {2, 3}})

	// The Petersen graph: outer cycle 0-1-2-3-4, spokes to 5..9, inner pentagram 5-7-9-6-8.
	petersen := [][2]uint32{
		{0, 1}, {1, 2}, {2, 3}, {0, 4}, {3, 4}, {0, 5}, {1, 6}, {2, 7}, {5, 7}, {3, 8}, {5, 8}, {6, 8}, {4, 9}, {6, 9}, {7, 9},
	}
	checkDecoded(t, "graph6", ">>graph6<<IheA@GUAo", 10, petersen)

	// 63 vertices need the long vertex count: `~` plus 3 bytes. Only the last pair, (61, 62), is an edge:
	// 1953 pairs fill 325 bytes plus 3 bits, so the last byte is 0b001000.
	long := "~??~" + strings.Repeat("?", 325) + string(rune(63+0b001000))
	checkDecoded(t, "graph6", long, 63, [][2]uint32{{61, 62}})
}

func TestGraph6Errors(t *testing.T) {
	cases := map[string]string{
		"empty":           "",
		"sparse6":         ":Fa@x^",
		"two graphs":      "C~\nC~",
		"bad byte":        "C}!",
		"too short":       "C",
		"too long":        "C~~",
		"cut vertex size": "~?",
	}

	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Graph6(strings.NewReader(input), graph.BIT_MAP); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}
