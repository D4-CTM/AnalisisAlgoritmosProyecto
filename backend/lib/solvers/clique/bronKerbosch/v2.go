package bronkerbosch

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/bits"
)

// Reports whether `g` contains a clique of size at least `k` using Bron–Kerbosch with
// cascading (k-1)-core pre-pruning and Eppstein–Löffler–Strash degeneracy ordering.
//
// Any graph kind is accepted: it is converted to a BitMapGraph first.
// When a k-clique is found and `out` is non-nil, `*out` is filled with the `k` vertex indices.
// Fails if `g` is nil, has 0 vertices, `k == 0`, the bitmap is invalid, or `ctx` is cancelled.
func SolverV2(ctx context.Context, g graph.Graph, k uint32, out *[]uint32) (bool, error) {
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
	order, alive := kCoreDegeneracyOrder(bmg.BitMap, verts, words, k-1)
	if uint32(len(order)) < k {
		return false, nil
	}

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

	after := alive
	before := make([]uint64, words)
	nextP := s.pAt(1)
	nextX := s.xAt(1)
	need := k - 1
	remaining := uint32(len(order))

	for _, v := range order {
		if remaining < k {
			return false, nil
		}

		bit := uint64(1) << (v % 64)
		wIdx := v / 64
		after[wIdx] &^= bit
		remaining--

		vRow := s.row(v)
		var nextPCount uint32
		for i := range words {
			inter := after[i] & vRow[i]
			nextP[i] = inter
			nextPCount += uint32(bits.OnesCount64(inter))
		}

		if nextPCount >= need {
			for i := range words {
				nextX[i] = before[i] & vRow[i]
			}
			s.current[0] = v
			if ok, err := s.search(1, nextPCount); err != nil || ok {
				return ok, err
			}
		}

		before[wIdx] |= bit
	}

	return false, nil
}

// Peels all vertices with degree < `minDeg` in cascade (computing the `minDeg`-core),
// then returns the surviving vertices in degeneracy order alongside their membership bitset.
func kCoreDegeneracyOrder(rows []uint64, verts, words, minDeg uint32) ([]uint32, []uint64) {
	deg := make([]uint32, verts)
	alive := make([]uint64, words)
	var maxDeg uint32

	for v := range verts {
		var d uint32
		base := uint64(v) * uint64(words)
		for i := range words {
			d += uint32(bits.OnesCount64(rows[base+uint64(i)]))
		}
		deg[v] = d
		if d > maxDeg {
			maxDeg = d
		}
		alive[v/64] |= uint64(1) << (v % 64)
	}

	// Phase 1: cascade-peel vertices with degree < minDeg.
	queue := make([]uint32, 0, verts)
	for v := range verts {
		if deg[v] < minDeg {
			queue = append(queue, v)
			alive[v/64] &^= uint64(1) << (v % 64)
		}
	}

	aliveCount := verts - uint32(len(queue))
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		base := uint64(u) * uint64(words)
		for w := range words {
			word := rows[base+uint64(w)] & alive[w]
			for word != 0 {
				b := uint32(bits.TrailingZeros64(word))
				nb := w*64 + b
				word &= word - 1

				deg[nb]--
				if deg[nb] < minDeg {
					alive[w] &^= uint64(1) << b
					aliveCount--
					queue = append(queue, nb)
				}
			}
		}
	}

	if aliveCount == 0 {
		return nil, alive
	}

	// Phase 2: Matula–Beck degeneracy ordering over the surviving core.
	buckets := make([][]uint32, maxDeg+1)
	inCore := make([]uint64, words)
	copy(inCore, alive)

	for w := range words {
		word := alive[w]
		for word != 0 {
			b := uint32(bits.TrailingZeros64(word))
			v := w*64 + b
			word &= word - 1
			buckets[deg[v]] = append(buckets[deg[v]], v)
		}
	}

	order := make([]uint32, 0, aliveCount)
	curDeg := uint32(0)

	for uint32(len(order)) < aliveCount {
		for curDeg <= maxDeg && len(buckets[curDeg]) == 0 {
			curDeg++
		}
		if curDeg > maxDeg {
			break
		}

		bucket := buckets[curDeg]
		v := bucket[len(bucket)-1]
		buckets[curDeg] = bucket[:len(bucket)-1]

		bit := uint64(1) << (v % 64)
		if inCore[v/64]&bit == 0 {
			continue // stale bucket entry
		}

		inCore[v/64] &^= bit
		order = append(order, v)

		base := uint64(v) * uint64(words)
		for w := range words {
			word := rows[base+uint64(w)] & inCore[w]
			for word != 0 {
				b := uint32(bits.TrailingZeros64(word))
				nb := w*64 + b
				word &= word - 1

				deg[nb]--
				d := deg[nb]
				buckets[d] = append(buckets[d], nb)
				if d < curDeg {
					curDeg = d
				}
			}
		}
	}

	return order, alive
}
