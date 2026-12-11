package utilities

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"math/bits"
	"slices"
	"sync"
)

// reachTables keeps Held–Karp tables of 2^MaxHeldKarpWindow words between searches, so each one doesn't allocate 4 MB.
var reachTables = sync.Pool{New: func() any {
	table := make([]uint32, 1<<MaxHeldKarpWindow)
	return &table
}}

// heldKarp is the exact search for windows too large to backtrack. ends[mask] is the bitmask of the vertices a path
// can stop at after starting at local 0 and visiting exactly the vertices of mask, so one word per subset holds every
// path end at once. Only the subsets that hold the start are filled.
func heldKarp(s *pathcover.State, w windowGraph, ends uint32) ([]int, bool) {
	full := uint32(1)<<len(w.adj) - 1
	table := reachTables.Get().(*[]uint32)
	defer reachTables.Put(table)
	reach := (*table)[:full+1]
	clear(reach)
	reach[1] = 1

	for mask := uint32(1); mask <= full; mask += 2 {
		if reach[mask] == 0 {
			continue
		}
		if !s.Tick() {
			return nil, false
		}

		for out := full &^ mask; out != 0; out &= out - 1 {
			u := bits.TrailingZeros32(out)
			if w.adj[u]&reach[mask] != 0 {
				reach[mask|1<<u] |= 1 << u
			}
		}
	}

	last := reach[full] & ends
	if last == 0 {
		return nil, false
	}

	return rebuildPath(w, reach, full, bits.TrailingZeros32(last)), true
}

// rebuildPath walks the ends table back from end: each step drops the current end from the subset and moves to a
// neighbour that ends a path over what is left.
func rebuildPath(w windowGraph, reach []uint32, full uint32, end int) []int {
	path := []int{end}
	for mask, cur := full, end; mask != 1; {
		mask &^= 1 << cur
		cur = bits.TrailingZeros32(reach[mask] & w.adj[cur])
		path = append(path, cur)
	}

	slices.Reverse(path)
	return path
}
