package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"slices"
)

// forcing is the scratch state of one propagate call. It is rebuilt from Adj and Forced on every call and dropped at
// the end, so it never has to be kept in step with the other stages.
type forcing struct {
	s         *pathcover.State
	deg       []int
	forcedDeg []int
	// other is, for an end of a path of forced edges, the path's other end; a vertex with no forced edge is its own.
	other []uint32
	// size is how many vertices the path holds, kept at both of its ends.
	size   []int
	queue  []uint32
	queued []bool

	changed bool
	// failed means the rules met a contradiction: no Hamiltonian cycle exists.
	failed bool
	// closed means the forced edges form a Hamiltonian cycle.
	closed bool
}

// newForcing reads the degrees and the forced paths of s, and queues every vertex.
func newForcing(s *pathcover.State) *forcing {
	f := &forcing{
		s:         s,
		deg:       make([]int, s.N),
		forcedDeg: make([]int, s.N),
		other:     make([]uint32, s.N),
		size:      make([]int, s.N),
		queued:    make([]bool, s.N),
	}
	for v := range uint32(s.N) {
		f.deg[v] = s.Degree(v)
		f.forcedDeg[v] = s.Forced[v].Count()
		f.push(v)
	}
	f.readPaths()

	return f
}

// readPaths walks every forced path once to record its ends and size. A forced cycle left over is a contradiction,
// unless it covers every vertex.
func (f *forcing) readPaths() {
	seen := make([]bool, f.s.N)
	for v := range uint32(f.s.N) {
		if seen[v] || f.forcedDeg[v] > 1 {
			continue
		}

		path := f.walk(v)
		for _, u := range path {
			seen[u] = true
		}
		end := path[len(path)-1]
		f.other[v], f.other[end] = end, v
		f.size[v], f.size[end] = len(path), len(path)
	}

	if slices.Contains(seen, false) {
		f.closed = len(f.walk(0)) == f.s.N
		f.failed = !f.closed
	}
}

// walk follows forced edges from v, never straight back, until it reaches an end, comes back to v or has taken n
// vertices, and returns the vertices in order.
func (f *forcing) walk(v uint32) []uint32 {
	path := []uint32{v}
	prev, cur := int64(-1), v
	for len(path) < f.s.N {
		next, ok := uint32(0), false
		for u := range f.s.Forced[cur].All() {
			if int64(u) != prev {
				next, ok = u, true
				break
			}
		}
		if !ok || next == v {
			break
		}

		path = append(path, next)
		prev, cur = int64(cur), next
	}

	return path
}

// push queues v unless it is already queued.
func (f *forcing) push(v uint32) {
	if !f.queued[v] {
		f.queued[v] = true
		f.queue = append(f.queue, v)
	}
}

// force marks u-v as an edge every cycle uses and joins the two forced paths it connects.
func (f *forcing) force(u, v uint32) {
	if f.failed || f.closed || f.s.Forced[u].Has(v) {
		return
	}
	if f.forcedDeg[u] == 2 || f.forcedDeg[v] == 2 {
		f.failed = true
		return
	}

	a, b := f.other[u], f.other[v]
	if a == v {
		// u and v end the same path: the edge closes it into a cycle.
		f.closed = f.size[u] == f.s.N
		f.failed = !f.closed
		if f.closed {
			f.s.Forced[u].Add(v)
			f.s.Forced[v].Add(u)
		}
		return
	}

	f.s.Forced[u].Add(v)
	f.s.Forced[v].Add(u)
	f.forcedDeg[u]++
	f.forcedDeg[v]++
	f.other[a], f.other[b] = b, a
	f.size[a], f.size[b] = f.size[u]+f.size[v], f.size[u]+f.size[v]
	f.changed = true
	f.push(u)
	f.push(v)
	f.dropShortClosing(a, b)
}

// dropShortClosing removes the edge between the ends a and b of a forced path that misses some vertex: using it would
// close a cycle short of a Hamiltonian one. On a path of two vertices that edge is the forced edge itself, and stays.
func (f *forcing) dropShortClosing(a, b uint32) {
	if a != b && f.size[a] < f.s.N && f.s.HasEdge(a, b) && !f.s.Forced[a].Has(b) {
		f.remove(a, b)
	}
}

// remove deletes the edge u-v, which no Hamiltonian cycle can use.
func (f *forcing) remove(u, v uint32) {
	f.s.RemoveEdge(u, v)
	f.deg[u]--
	f.deg[v]--
	f.changed = true
	f.push(u)
	f.push(v)
}
