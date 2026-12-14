package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
)

// MaxCycleDfs is the largest graph SolveCycle searches by backtracking: a window keeps one bit per vertex in a uint32.
const MaxCycleDfs = 32

// SolveCycle reports whether g has a Hamiltonian cycle by running one window search on the whole graph: a path from
// vertex 0 through every vertex that ends next to 0. With useHeldKarp it always runs Held–Karp (up to
// MaxHeldKarpWindow vertices), otherwise the backtracking search (up to MaxCycleDfs), whatever the size. Unlike the
// window stages it is exact, because the window holds every vertex and no piece limits its steps.
// Fails on graphs with fewer than 3 vertices or more than the search takes, on a vertex with 1 or fewer edges, or with
// ctx.Err() once `ctx` is done.
func SolveCycle(ctx context.Context, g graph.Graph, useHeldKarp bool) (bool, error) {
	verts := g.Vertices()
	limit := uint32(MaxCycleDfs)
	if useHeldKarp {
		limit = MaxHeldKarpWindow
	}

	if verts == 1 {
		return false, fmt.Errorf("Single node graph")
	}
	if verts < 3 {
		return false, fmt.Errorf("Hamiltonian cycle graph's require at least 3 nodes")
	}
	if verts > limit {
		return false, fmt.Errorf("The search supports at most %d nodes, got %d", limit, verts)
	}

	s, err := pathcover.NewState(g, 0)
	if err != nil {
		return false, err
	}
	if err := s.CheckDegrees(); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.SetContext(ctx)

	vertices := make([]uint32, verts)
	var ends uint32
	for v := range verts {
		vertices[v] = v
		if s.HasEdge(0, v) {
			ends |= 1 << v
		}
	}

	w := newWindowGraph(s, vertices)
	var ok bool
	switch {
	case stranded(w, uint32(1)<<len(w.adj)-1, 1, 0, ends):
	case useHeldKarp:
		_, ok = heldKarp(s, w, ends)
	default:
		_, ok = pathDfs(s, w, ends)
	}

	if s.Stopped() {
		return false, ctx.Err()
	}

	return ok, nil
}
