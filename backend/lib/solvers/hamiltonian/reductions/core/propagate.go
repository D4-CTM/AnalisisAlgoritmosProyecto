package core

import pathcover "backend/lib/solvers/hamiltonian/pathCover/core"

// Propagate applies, until nothing changes, the rules every Hamiltonian cycle obeys:
//   - a vertex with 2 edges uses both, so they are forced;
//   - a vertex with 2 forced edges uses no other, so the rest are removed;
//   - the edge joining the two ends of a forced path that misses a vertex would close a short cycle, so it is removed.
//
// Every removed edge is one no Hamiltonian cycle uses, so the graph keeps exactly its cycles. A vertex left with fewer
// than 2 edges, one with 3 forced, or a short forced cycle proves there is none; forced edges through every vertex are
// the cycle itself. The bookkeeping (degrees, path ends, the queue) lives in forcing.go.
func Propagate(s *pathcover.State) bool {
	f := newForcing(s)
	for len(f.queue) > 0 && !f.failed && !f.closed {
		if !s.Tick() {
			return false
		}

		v := f.queue[0]
		f.queue = f.queue[1:]
		f.queued[v] = false

		// Too few edges, or too many forced: no cycle.
		if f.deg[v] < 2 || f.forcedDeg[v] > 2 {
			f.failed = true
			break
		}
		// 2 forced edges: remove the rest.
		if f.forcedDeg[v] == 2 && f.deg[v] > 2 {
			for _, u := range neighbours(s, v) {
				if !s.Forced[v].Has(u) {
					f.remove(v, u)
				}
			}
		}
		// Only 2 edges: force both.
		if f.deg[v] == 2 && f.forcedDeg[v] < 2 {
			for _, u := range neighbours(s, v) {
				f.force(v, u)
			}
		}
		// v ends a forced path: the edge back to its other end would close a short cycle.
		if f.forcedDeg[v] <= 1 {
			f.dropShortClosing(v, f.other[v])
		}
	}

	switch {
	case f.failed:
		s.Status = pathcover.ProvenNone
	case f.closed:
		s.Status = pathcover.Found
		s.Cycle = f.walk(0)
		s.Stats.ClosedBy = "propagate"
	}

	progress := f.changed || f.failed || f.closed
	if progress {
		s.Moved("propagate")
	}
	return progress
}

// neighbours returns v's usable neighbours as a list, so the caller can change v's edges while it goes through them.
func neighbours(s *pathcover.State, v uint32) []uint32 {
	var out []uint32
	for u := range s.Adj[v].All() {
		out = append(out, u)
	}

	return out
}
