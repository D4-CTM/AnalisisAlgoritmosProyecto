package bronkerbosch

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/bits"
)

// Recursive state for Bron–Kerbosch with Tomita pivoting over a flat, row-major bitmap.
// P, X and the branch-candidate bitsets are stored in pre-allocated pools indexed by recursion depth
// so the search performs zero heap allocations per recursive call.
type bkSolver struct {
	rows    []uint64 // vertex `i` owns rows[i*words : (i+1)*words]
	pPool   []uint64 // depth `d` owns pPool[d*words : (d+1)*words]
	xPool   []uint64 // depth `d` owns xPool[d*words : (d+1)*words]
	cPool   []uint64 // depth `d` owns cPool[d*words : (d+1)*words] (P \ N(pivot))
	current []uint32 // vertices currently in R, length k
	words   uint32   // uint64 words per row
	verts   uint32
	k       uint32
	out     *[]uint32
	ctx     context.Context
	steps   uint32 // recursive calls so far; ctx is checked every 2^16 calls
}

// Reports whether `g` contains a clique of size at least `k` using Bron–Kerbosch with Tomita pivoting.
// Any graph kind is accepted: it is converted to a BitMapGraph first.
//
// When a k-clique is found and `out` is non-nil, `*out` is filled with the `k` vertex indices.
// Fails if `g` is nil, has 0 vertices, `k == 0`, the bitmap is invalid, or `ctx` is cancelled.
func SolverV1(ctx context.Context, g graph.Graph, k uint32, out *[]uint32) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if g == nil {
		return false, fmt.Errorf("Graph cannot be nil")
	}

	verts := g.Vertices()
	if verts == 0 {
		return false, fmt.Errorf("Graph must have at least 1 vertex")
	}

	if k == 0 {
		return false, fmt.Errorf("Target clique size k must be at least 1")
	}

	bmg, err := graph.ToBitMap(g)
	if err != nil {
		return false, err
	}

	if err := bmg.Validate(); err != nil {
		return false, err
	}

	if k > verts {
		return false, nil
	}

	if k == 1 {
		if out != nil {
			*out = []uint32{0}
		}
		return true, nil
	}

	words := (verts + 63) / 64
	s := bkSolver{
		rows:    bmg.BitMap,
		pPool:   make([]uint64, uint64(k)*uint64(words)),
		xPool:   make([]uint64, uint64(k)*uint64(words)),
		cPool:   make([]uint64, uint64(k)*uint64(words)),
		current: make([]uint32, k),
		words:   words,
		verts:   verts,
		k:       k,
		out:     out,
		ctx:     ctx,
	}

	// Only vertices with degree >= k-1 can belong to a k-clique.
	p0 := s.pAt(0)
	var pCount uint32
	minDeg := int(k - 1)
	for v := range verts {
		deg := 0
		for _, word := range s.row(v) {
			deg += bits.OnesCount64(word)
		}
		if deg >= minDeg {
			p0[v/64] |= uint64(1) << (v % 64)
			pCount++
		}
	}

	if pCount < k {
		return false, nil
	}

	return s.search(0, pCount)
}

func (s *bkSolver) row(v uint32) []uint64 {
	start := uint64(v) * uint64(s.words)
	return s.rows[start : start+uint64(s.words)]
}

func (s *bkSolver) pAt(depth uint32) []uint64 {
	start := uint64(depth) * uint64(s.words)
	return s.pPool[start : start+uint64(s.words)]
}

func (s *bkSolver) xAt(depth uint32) []uint64 {
	start := uint64(depth) * uint64(s.words)
	return s.xPool[start : start+uint64(s.words)]
}

func (s *bkSolver) cAt(depth uint32) []uint64 {
	start := uint64(depth) * uint64(s.words)
	return s.cPool[start : start+uint64(s.words)]
}

// Explores extensions of `current[:depth]` using candidates in P[depth] and excluded set X[depth].
// Stops as soon as a k-clique is found and prunes any branch where `depth + pCount < k`.
func (s *bkSolver) search(depth, pCount uint32) (bool, error) {
	if depth+pCount < s.k {
		return false, nil
	}

	// Every vertex in P[depth] is adjacent to all `depth` vertices already in R.
	// If only one more vertex is needed, any candidate in P[depth] completes a k-clique.
	if depth == s.k-1 {
		p := s.pAt(depth)
		for w, word := range p {
			if word != 0 {
				v := uint32(w)*64 + uint32(bits.TrailingZeros64(word))
				s.current[depth] = v
				if s.out != nil {
					res := make([]uint32, s.k)
					copy(res, s.current)
					*s.out = res
				}
				return true, nil
			}
		}
		return false, nil
	}

	s.steps++
	if s.steps&0xFFFF == 0 {
		if err := s.ctx.Err(); err != nil {
			return false, err
		}
	}

	p := s.pAt(depth)
	x := s.xAt(depth)

	// Tomita pivoting: choose u in P U X maximizing |P ∩ N(u)| to minimize branching in P \ N(u).
	pivot := s.choosePivot(p, x)
	pivotRow := s.row(pivot)

	cands := s.cAt(depth)
	for w := range s.words {
		cands[w] = p[w] &^ pivotRow[w]
	}

	nextP := s.pAt(depth + 1)
	nextX := s.xAt(depth + 1)
	need := s.k - depth - 1

	for w := range s.words {
		word := cands[w]
		for word != 0 {
			bitIdx := uint32(bits.TrailingZeros64(word))
			bit := uint64(1) << bitIdx
			v := w*64 + bitIdx
			word &= word - 1

			s.current[depth] = v

			vRow := s.row(v)
			var nextPCount uint32
			for i := range s.words {
				inter := p[i] & vRow[i]
				nextP[i] = inter
				nextPCount += uint32(bits.OnesCount64(inter))
			}

			if nextPCount >= need {
				for i := range s.words {
					nextX[i] = x[i] & vRow[i]
				}
				if ok, err := s.search(depth+1, nextPCount); err != nil || ok {
					return ok, err
				}
			}

			// Move v from P to X.
			p[w] &^= bit
			x[w] |= bit
			pCount--
			if depth+pCount < s.k {
				return false, nil
			}
		}
	}

	return false, nil
}

// Selects the vertex `u` in `p U x` with the most neighbors inside `p`.
func (s *bkSolver) choosePivot(p, x []uint64) uint32 {
	var best uint32
	bestCount := -1

	for w := range s.words {
		union := p[w] | x[w]
		for union != 0 {
			bitIdx := uint32(bits.TrailingZeros64(union))
			u := w*64 + bitIdx
			union &= union - 1

			uRow := s.row(u)
			count := 0
			for i := range s.words {
				count += bits.OnesCount64(p[i] & uRow[i])
			}
			if count > bestCount {
				bestCount = count
				best = u
			}
		}
	}

	return best
}
