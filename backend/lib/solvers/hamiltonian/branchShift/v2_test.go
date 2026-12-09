package branchshift

import (
	"backend/lib/structures/dfs"
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
	"testing"
)

// The DFS line is 0 1 2 3 4 5 on matrix and bitmap graphs.
//
//	closes: 3 ~ 5 and 4 ~ 0, so the last stretch 3 4 5 rewires to 3 5 4, which ends next to the root
//	no cycle: 2 ~ 4, 2 ~ 5 and 0 ~ 4. Every vertex has 2 edges or more and none is a cut vertex, but a cycle needs a
//	path 1 → 4 through 2, 3 and 5, and 3 and 5 both only reach 2 and 4
func TestCloseWindow(t *testing.T) {
	line := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}}
	tests := []struct {
		name   string
		extra  [][2]uint32
		closes bool
	}{
		{"closes", [][2]uint32{{3, 5}, {4, 0}}, true},
		{"no cycle", [][2]uint32{{2, 4}, {2, 5}, {4, 0}}, false},
	}

	for _, tc := range tests {
		for _, kind := range []graph.GraphType{graph.MATRIX, graph.BIT_MAP} {
			d, err := dfs.RunDfs(build(t, kind, 6, append(slices.Clone(line), tc.extra...)), 0, -1)
			if err != nil {
				t.Fatal(err)
			}

			closed, err := closeWindow(context.Background(), d)
			if err != nil {
				t.Fatal(err)
			}
			if closed != tc.closes {
				t.Fatalf("%s kind %d: closeWindow = %v, want %v", tc.name, kind, closed, tc.closes)
			}

			after, _ := d.Line()
			if len(after) != 6 {
				t.Fatalf("%s kind %d: the line lost vertices: %v", tc.name, kind, after)
			}
			for i := 1; i < len(after); i++ {
				if !slices.Contains(d.Adj[after[i-1]], after[i]) {
					t.Fatalf("%s kind %d: line %v steps along a non-edge", tc.name, kind, after)
				}
			}
			if closed && !slices.Contains(d.Adj[d.Root], after[len(after)-1]) {
				t.Errorf("%s kind %d: line %v doesn't end next to the root", tc.name, kind, after)
			}
		}
	}
}
