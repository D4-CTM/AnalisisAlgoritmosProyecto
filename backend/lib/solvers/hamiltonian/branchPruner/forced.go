package branchpruner

import (
	"backend/lib/structures/bfs"
	"slices"
)

// The edges every Hamiltonian cycle uses, at most two per vertex, and the edges none can use. A vertex with 2 edges
// left uses both; one with 2 forced edges can't use the rest; and the edge between the two ends of a forced path
// would close a cycle shorter than every vertex, so it can't be used either. Each rule can fire the others, so they
// run until nothing changes. `ok` is false when they prove there is no Hamiltonian cycle: a vertex left with fewer
// than 2 edges, more than 2 forced, or forced edges that close a short cycle. The edges are read from the tree, so it
// works at any point of the pruning
// Function created by claude
func forcedEdges(b *bfs.BfsTree) (forced [][]uint32, unusable [][2]uint32, ok bool) {
	n := b.VertCount
	adj := make([][]uint32, n)
	for v := range n {
		adj[v] = slices.Concat(b.Sons[v], b.Cross[v])
		if p := b.Parent[v]; p != v {
			adj[v] = append(adj[v], p)
		}
		slices.Sort(adj[v])
		adj[v] = slices.Compact(adj[v])
	}

	// A vertex that ends a forced path knows the path's other end and its length. One with no forced edge is a path
	// of its own
	forced = make([][]uint32, n)
	other, size := make([]uint32, n), make([]uint32, n)
	for v := range n {
		other[v], size[v] = v, 1
	}

	// The vertices whose edges changed since they were last looked at
	queue := make([]uint32, 0, n)
	queued := make([]bool, n)
	push := func(vs ...uint32) {
		for _, v := range vs {
			if !queued[v] {
				queued[v] = true
				queue = append(queue, v)
			}
		}
	}
	for v := range n {
		push(v)
	}

	remove := func(v, u uint32) {
		adj[v] = slices.DeleteFunc(adj[v], func(x uint32) bool { return x == u })
		adj[u] = slices.DeleteFunc(adj[u], func(x uint32) bool { return x == v })
		unusable = append(unusable, [2]uint32{v, u})
		push(v, u)
	}
	force := func(v, u uint32) bool {
		if len(forced[v]) == 2 || len(forced[u]) == 2 {
			return false
		}
		a, c := other[v], other[u]
		// v and u end the same path: the edge closes it, which only a path through every vertex may do
		if a == u && size[v] < n {
			return false
		}

		forced[v] = append(forced[v], u)
		forced[u] = append(forced[u], v)
		push(v, u)
		if a == u {
			return true
		}

		s := size[v] + size[u]
		other[a], other[c] = c, a
		size[a], size[c] = s, s
		if s < n && slices.Contains(adj[a], c) && !slices.Contains(forced[a], c) {
			remove(a, c)
		}
		return true
	}

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		queued[v] = false

		if len(adj[v]) < 2 {
			return nil, nil, false
		}
		if len(adj[v]) == 2 {
			for _, u := range slices.Clone(adj[v]) {
				if !slices.Contains(forced[v], u) && !force(v, u) {
					return nil, nil, false
				}
			}
		}
		if len(forced[v]) == 2 {
			for _, u := range slices.Clone(adj[v]) {
				if !slices.Contains(forced[v], u) {
					remove(v, u)
				}
			}
		}
	}

	return forced, unusable, true
}

// Reports whether the forced edges (see forcedEdges) prove there is no Hamiltonian cycle
// Function created by claude
func noCycleForced(b *bfs.BfsTree) bool {
	_, _, ok := forcedEdges(b)
	return !ok
}

// Takes the `unusable` edges out of the tree. A tree edge among them is cut first, leaving what hung below it as a
// piece with a branch of its own
// Function created by claude
func dropEdges(b *bfs.BfsTree, unusable [][2]uint32) {
	for _, e := range unusable {
		u, v := e[0], e[1]
		if b.Parent[u] == v {
			u, v = v, u
		}
		if b.Parent[v] == u && u != v {
			b.Cut(v)
			b.SetBranch(v, b.NewBranch(v))
		}
		b.DelCross(u, v)
	}
}

// The cycle the forced edges make when every vertex has two, from `root`. Nil when some vertex has fewer
// Function created by claude
func forcedCycle(forced [][]uint32, root uint32) []uint32 {
	for _, f := range forced {
		if len(f) != 2 {
			return nil
		}
	}

	seq := []uint32{root}
	for prev, cur := root, forced[root][0]; cur != root; {
		seq = append(seq, cur)
		next := forced[cur][0]
		if next == prev {
			next = forced[cur][1]
		}
		prev, cur = cur, next
	}
	if len(seq) != len(forced) {
		return nil
	}
	return seq
}
