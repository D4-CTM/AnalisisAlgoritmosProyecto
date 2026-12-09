package branchshift

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"slices"
)

// propagate deletes the edges of the graph with adjacency `adj` that no Hamiltonian cycle can use and forces the ones
// every cycle must use, until nothing changes (see forcing.run). A vertex with 2 edges forces both; a vertex with 2
// forced edges loses the others; and the edge between the two ends of a chain of forced edges goes, since it would close
// a cycle short of every vertex.
// Returns the edges left, which hold a Hamiltonian cycle exactly when `adj` does.
// `decided` is true when the forcing alone settles it, with `found` its answer: a cycle of forced edges through every
// vertex, or a contradiction (a vertex left with fewer than 2 edges, one with 3 forced, or a short forced cycle).
// Fails with ctx.Err() once `ctx` is done.
// Function created by claude
func propagate(ctx context.Context, adj [][]uint32) (left [][]uint32, decided, found bool, err error) {
	f := newForcing(adj)
	if err := f.run(ctx); err != nil {
		return nil, false, false, err
	}

	if stats != nil {
		forced, gone := 0, 0
		for _, st := range f.status {
			switch st {
			case EDGE_FORCED:
				forced++
			case EDGE_GONE:
				gone++
			}
		}
		stats.ForcedEdges += forced / 2
		stats.RemovedEdges += gone / 2
	}
	if f.done {
		return nil, true, f.found, nil
	}
	return f.left(), false, false, nil
}

// What an edge is to a forcing state
const (
	EDGE_FREE int8 = iota
	EDGE_FORCED
	EDGE_GONE
)

// forcing is the state of propagate's rules over a graph: which edges are forced or gone, and the chains the forced
// edges form. A worklist (queue) holds the vertices a change touched, so only those are checked again.
type forcing struct {
	adj     [][]uint32
	off     []int    // where each vertex's edges start in status
	status  []int8   // per vertex, per neighbour in adj order: EDGE_FREE, EDGE_FORCED or EDGE_GONE
	deg     []int    // edges not gone, per vertex
	nForced []int    // forced edges, per vertex
	end     []uint32 // for a vertex ending a chain of forced edges, the chain's other end
	size    []int    // for a vertex ending a chain, the vertices on it
	queue   []uint32 // vertices to check again
	done    bool     // the rules settled the answer
	found   bool     // that answer, when done
}

// newForcing returns the state of the graph with adjacency `adj` before any rule, with every vertex to check.
// Function created by claude
func newForcing(adj [][]uint32) *forcing {
	n := len(adj)
	f := &forcing{adj: adj, off: make([]int, n+1), deg: make([]int, n), nForced: make([]int, n), end: make([]uint32, n), size: make([]int, n)}
	for v := range n {
		f.off[v+1] = f.off[v] + len(adj[v])
		f.deg[v] = len(adj[v])
		f.end[v], f.size[v] = uint32(v), 1
		f.queue = append(f.queue, uint32(v))
	}
	f.status = make([]int8, f.off[n])
	return f
}

// at returns where the edge v-x sits in status, from v's side.
func (f *forcing) at(v, x uint32) int {
	return f.off[v] + slices.Index(f.adj[v], x)
}

// remove marks u-w gone and queues both ends.
// Function created by claude
func (f *forcing) remove(u, w uint32) {
	f.status[f.at(u, w)], f.status[f.at(w, u)] = EDGE_GONE, EDGE_GONE
	f.deg[u]--
	f.deg[w]--
	f.queue = append(f.queue, u, w)
}

// force marks u-w forced and joins the chains it ends; the edge between the new chain's ends goes, unless the chain
// holds every vertex, which makes that edge close a Hamiltonian cycle. Settles the answer on a contradiction (an end
// already with 2 forced edges, or a forced cycle short of every vertex) or on that cycle.
// Function created by claude
func (f *forcing) force(u, w uint32) {
	n := len(f.adj)
	if f.nForced[u] == 2 || f.nForced[w] == 2 {
		f.done, f.found = true, false
		return
	}
	a, b := f.end[u], f.end[w]
	if a == w {
		f.done, f.found = true, f.size[a] == n
		return
	}

	f.status[f.at(u, w)], f.status[f.at(w, u)] = EDGE_FORCED, EDGE_FORCED
	f.nForced[u]++
	f.nForced[w]++
	f.queue = append(f.queue, u, w)
	s := f.size[u] + f.size[w]
	f.end[a], f.end[b], f.size[a], f.size[b] = b, a, s, s

	if k := slices.Index(f.adj[a], b); k >= 0 && f.status[f.off[a]+k] == EDGE_FREE {
		if s == n {
			f.done, f.found = true, true
			return
		}
		f.remove(a, b)
	}
}

// run applies the rules to the queued vertices, and to every vertex a change queues, until none is left or the answer
// is settled: fewer than 2 edges is a contradiction, 2 edges are both forced, and 2 forced edges remove the others.
// Fails with ctx.Err() once `ctx` is done.
// Function created by claude
func (f *forcing) run(ctx context.Context) error {
	for steps := 0; len(f.queue) > 0 && !f.done; steps++ {
		if steps&0xFFFF == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		v := f.queue[len(f.queue)-1]
		f.queue = f.queue[:len(f.queue)-1]

		if f.deg[v] < 2 {
			f.done, f.found = true, false
			return nil
		}
		for k, x := range f.adj[v] {
			st := f.status[f.off[v]+k]
			switch {
			case f.done:
				return nil
			case st == EDGE_FREE && f.deg[v] == 2:
				f.force(v, x)
			case st == EDGE_FREE && f.nForced[v] == 2:
				f.remove(v, x)
			}
		}
	}
	return nil
}

// left returns the adjacency of the edges not gone.
// Function created by claude
func (f *forcing) left() [][]uint32 {
	left := make([][]uint32, len(f.adj))
	for v, ns := range f.adj {
		for k, x := range ns {
			if f.status[f.off[v]+k] != EDGE_GONE {
				left[v] = append(left[v], x)
			}
		}
		slices.Sort(left[v])
	}
	return left
}

// graphOf returns the bitmap graph with adjacency `adj`.
// Function created by claude
func graphOf(adj [][]uint32) (graph.Graph, error) {
	g, err := graph.NewEmpty(uint32(len(adj)), graph.BIT_MAP)
	if err != nil {
		return nil, err
	}
	for v, ns := range adj {
		for _, x := range ns {
			if uint32(v) < x {
				g.AddEdge(uint32(v), x, 1)
			}
		}
	}
	return g, nil
}

// V6 is V5 on the graph left after propagate: before the tree is built, and again on every piece a split leaves, it
// deletes the edges no Hamiltonian cycle can use, which can also settle the answer on its own.
// `false` means "not found", except on a disconnected graph, one with a cut vertex, one with a 2-vertex cut with
// 3 or more sides, or one where the forcing meets a contradiction, which have none.
// Fails if a vertex has 1 edge or fewer.
// Function created by claude
func V6(ctx context.Context, g graph.Graph) (bool, error) {
	return run(ctx, g, options{windows: true, splits: true, warnsdorff: true, lines: true, propagate: true})
}
