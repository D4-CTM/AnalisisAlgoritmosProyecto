package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"
)

// The backtracking search and Held–Karp agree on every small window, and each path they give is real.
func TestWindowSearchesAgree(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 0))
	s := &pathcover.State{}
	for k := 2; k <= MaxDfsWindow; k++ {
		for i := range 40 {
			w := windowGraph{vertices: make([]uint32, k), adj: make([]uint32, k)}
			for a := range k {
				for b := a + 1; b < k; b++ {
					if r.Float64() < 0.4 {
						w.adj[a] |= 1 << b
						w.adj[b] |= 1 << a
					}
				}
			}
			ends := r.Uint32() & (1<<k - 1)
			what := fmt.Sprintf("k=%d #%d", k, i)

			dfsPath, dfsOk := pathDfs(s, w, ends)
			hkPath, hkOk := heldKarp(s, w, ends)
			if dfsOk != hkOk {
				t.Fatalf("%s: dfs says %v, held-karp %v", what, dfsOk, hkOk)
			}
			for _, path := range [][]int{dfsPath, hkPath} {
				if dfsOk {
					checkWindowPath(t, w, ends, path, what)
				}
			}
		}
	}
}

// checkWindowPath fails unless path visits every window vertex once, from 0 to a vertex in ends, along window edges.
func checkWindowPath(t *testing.T, w windowGraph, ends uint32, path []int, what string) {
	t.Helper()
	var seen uint32
	for i, v := range path {
		if i > 0 && w.adj[path[i-1]]&(1<<v) == 0 {
			t.Fatalf("%s: %v steps along a missing edge", what, path)
		}
		seen |= 1 << v
	}
	if len(path) != len(w.adj) || bits.OnesCount32(seen) != len(w.adj) || path[0] != 0 || ends&(1<<path[len(path)-1]) == 0 {
		t.Fatalf("%s: %v is not a path through all %d vertices from 0 to %b", what, path, len(w.adj), ends)
	}
}

// A window with no path is remembered, and asking again gives the same answer without a search; a path is still found.
func TestWindowPathRemembersFailures(t *testing.T) {
	s := testgraphs.FreshState(t, 4, [][2]uint32{{0, 1}, {1, 2}, {2, 3}})

	// From 1, the path 0-1-2-3 can't reach both 0 and 3.
	for range 2 {
		if path, ok := WindowPath(s, []uint32{1, 0, 2, 3}, 0b1111); ok {
			t.Fatalf("found %v", path)
		}
	}
	if len(s.FailedWindows) != 1 {
		t.Errorf("%d failed windows remembered, want 1", len(s.FailedWindows))
	}

	path, ok := WindowPath(s, []uint32{0, 1, 2, 3}, 1<<3)
	if !ok || fmt.Sprint(path) != "[0 1 2 3]" {
		t.Errorf("got %v (ok %v), want [0 1 2 3]", path, ok)
	}
}
