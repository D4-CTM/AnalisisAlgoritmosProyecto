package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"encoding/binary"
)

// MaxDfsWindow is the largest window the backtracking search takes; larger ones go to Held–Karp.
const MaxDfsWindow = 12

// MaxHeldKarpWindow is the largest window searched at all: Held–Karp keeps one word per subset, 2^k of them.
const MaxHeldKarpWindow = 20

// windowGraph is the small graph an exact search runs on: local vertex i is vertices[i], and adj[i] is the bitmask of
// the local vertices it may step to. Local vertex 0 is where every path starts.
type windowGraph struct {
	vertices []uint32
	adj      []uint32
}

// newWindowGraph builds the window over vertices. A vertex inside a piece (not one of its ends) may only step to its
// two piece neighbours, so the search keeps the pieces whole and has far fewer paths to try.
func newWindowGraph(s *pathcover.State, vertices []uint32) windowGraph {
	w := windowGraph{vertices: vertices, adj: make([]uint32, len(vertices))}
	for i, u := range vertices {
		for j := i + 1; j < len(vertices); j++ {
			v := vertices[j]
			if !s.HasEdge(u, v) || !keepsChain(s, u, v) || !keepsChain(s, v, u) {
				continue
			}

			w.adj[i] |= 1 << j
			w.adj[j] |= 1 << i
		}
	}

	return w
}

// keepsChain reports whether stepping from v to u leaves v's piece whole: always, unless v sits inside a piece and u
// is not one of its two piece neighbours.
func keepsChain(s *pathcover.State, v, u uint32) bool {
	p := s.PieceOf[v]
	if p == pathcover.NoIndex {
		return true
	}

	piece, j := s.Pieces[p], int(s.Pos[v])
	if j == 0 || j == len(piece)-1 {
		return true
	}

	return piece[j-1] == u || piece[j+1] == u
}

// innerPieceMask returns the bitmask of the window vertices that sit inside a piece, whose steps keepsChain limits. The
// same vertices with other inner piece vertices make another window graph, so it is part of the failed-window key.
func innerPieceMask(s *pathcover.State, vertices []uint32) uint32 {
	var mask uint32
	for i, v := range vertices {
		if p := s.PieceOf[v]; p != pathcover.NoIndex && s.Pos[v] > 0 && int(s.Pos[v]) < len(s.Pieces[p])-1 {
			mask |= 1 << i
		}
	}

	return mask
}

// WindowPath searches a path through every window vertex from local 0 to a vertex in ends, keeping the pieces whole.
// It returns the path in the graph's labels. A search that
// already failed on the same window is not run again: see pathcover.State.FailedWindows.
func WindowPath(s *pathcover.State, vertices []uint32, ends uint32) ([]uint32, bool) {
	inner := innerPieceMask(s, vertices)
	key := binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, ends), inner)
	for _, v := range vertices {
		key = binary.LittleEndian.AppendUint32(key, v)
	}
	if s.FailedWindows[string(key)] {
		s.Count("memoSkip")
		return nil, false
	}

	path, ok := hamiltonianPath(s, newWindowGraph(s, vertices), ends)
	if !ok {
		if !s.Stopped() {
			if s.FailedWindows == nil {
				s.FailedWindows = map[string]bool{}
			}
			s.FailedWindows[string(key)] = true
		}
		return nil, false
	}

	labels := make([]uint32, len(path))
	for i, local := range path {
		labels[i] = vertices[local]
	}

	return labels, true
}

// hamiltonianPath returns, as local indexes, a path through every vertex of w from 0 to a vertex in ends: by
// backtracking up to MaxDfsWindow vertices, by Held–Karp above. A window where some vertex already lacks the edges a
// path through it needs is turned down before either search.
func hamiltonianPath(s *pathcover.State, w windowGraph, ends uint32) ([]int, bool) {
	if stranded(w, uint32(1)<<len(w.adj)-1, 1, 0, ends) {
		return nil, false
	}
	if len(w.adj) <= MaxDfsWindow {
		path, ok := pathDfs(s, w, ends)
		if ok {
			s.Count("dfsFound")
		}
		return path, ok
	}

	path, ok := heldKarp(s, w, ends)
	if ok {
		s.Count("hkFound")
	}
	return path, ok
}
