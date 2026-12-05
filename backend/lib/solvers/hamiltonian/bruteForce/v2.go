package bruteforce

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/bits"
)

// Backtracking state over a flat, row-major bitmap (same layout as graph.BitMapGraph).
type bitSolver struct {
	rows    []uint64 // vertex `i` owns rows[i*words : (i+1)*words]
	visited []uint64 // bit `j` set when vertex `j` is already on the path
	words   uint32   // uint64 words per row
	verts   uint32
	ctx     context.Context
	steps   uint32 // `solve` calls so far; ctx is checked every 2^16 of them
}

// Reports whether `g` has a Hamiltonian cycle.
// Any graph kind is accepted: it is converted to a BitMapGraph first.
// Fails if a vertex has 1 or fewer edges, which stops the search before it starts, or with ctx.Err() once `ctx` is done.
func SolverV2(ctx context.Context, g graph.Graph) (bool, error) {
	verts := g.Vertices()

	if verts == 1 {
		return false, fmt.Errorf("Single node graph")
	}

	if verts < 3 {
		return false, fmt.Errorf("Hamiltonian cycle graph's require at least 3 nodes")
	}

	bmg, err := graph.ToBitMap(g)
	if err != nil {
		return false, err
	}

	words := (verts + 63) / 64
	s := bitSolver{
		rows:    bmg.BitMap,
		visited: make([]uint64, words),
		words:   words,
		verts:   verts,
		ctx:     ctx,
	}

	if err := s.checkDegrees(); err != nil {
		return false, err
	}

	s.visited[0] = 1

	return s.solve(0, 0, 1)
}

// Fails on the first vertex with 1 or fewer edges: such a graph can't have a Hamiltonian cycle.
func (s *bitSolver) checkDegrees() error {
	for v := range s.verts {
		deg := 0
		for _, word := range s.row(v) {
			deg += bits.OnesCount64(word)
		}

		if deg <= 1 {
			return fmt.Errorf("Vertex #%d needs more than 1 edges", v)
		}
	}

	return nil
}

func (s *bitSolver) row(v uint32) []uint64 {
	return s.rows[v*s.words : (v+1)*s.words]
}

// Grows the path from `head`, alternating ends on every step (the next call extends `tail`).
// `count` is the amount of vertices already on the path. Once every vertex is on it,
// the path closes into a cycle only if both ends are connected.
func (s *bitSolver) solve(head, tail, count uint32) (bool, error) {
	if count == s.verts {
		return s.rows[head*s.words+tail/64]>>(tail%64)&1 == 1, nil
	}

	s.steps++
	if s.steps&0xFFFF == 0 {
		if err := s.ctx.Err(); err != nil {
			return false, err
		}
	}

	for w, word := range s.row(head) {
		// Unvisited neighbors of `head`, 64 at a time.
		candidates := word &^ s.visited[w]
		for candidates != 0 {
			b := uint32(bits.TrailingZeros64(candidates))
			bit := uint64(1) << b

			s.visited[w] |= bit
			if ok, err := s.solve(tail, uint32(w)*64+b, count+1); err != nil || ok {
				return ok, err
			}
			s.visited[w] &^= bit

			candidates &= candidates - 1 // clear the lowest set bit
		}
	}

	return false, nil
}
