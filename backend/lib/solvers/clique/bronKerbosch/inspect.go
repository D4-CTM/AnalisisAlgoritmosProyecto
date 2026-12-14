package bronkerbosch

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/bits"
)

// InspectMetrics records internal search-tree statistics for a Bron–Kerbosch execution
// without adding any overhead to the production `SolverV1` / `SolverV2` hot loops.
type InspectMetrics struct {
	RecursiveCalls    uint64 `json:"recursiveCalls"`
	PivotsChosen      uint64 `json:"pivotsChosen"`
	BranchesPruned    uint64 `json:"branchesPruned"`
	InitialCandidates uint32 `json:"initialCandidates"`
	MaxDepth          uint32 `json:"maxDepth"`
}

type inspectSolver struct {
	bkSolver
	metrics InspectMetrics
}

// InspectV1 mirrors SolverV1 while collecting internal branching metrics.
func InspectV1(ctx context.Context, g graph.Graph, k uint32) (bool, []uint32, InspectMetrics, error) {
	var metrics InspectMetrics
	if err := ctx.Err(); err != nil {
		return false, nil, metrics, err
	}
	if g == nil {
		return false, nil, metrics, fmt.Errorf("Graph cannot be nil")
	}

	verts := g.Vertices()
	if verts == 0 {
		return false, nil, metrics, fmt.Errorf("Graph must have at least 1 vertex")
	}
	if k == 0 {
		return false, nil, metrics, fmt.Errorf("Target clique size k must be at least 1")
	}

	bmg, err := graph.ToBitMap(g)
	if err != nil {
		return false, nil, metrics, err
	}
	if err := bmg.Validate(); err != nil {
		return false, nil, metrics, err
	}

	if k > verts {
		return false, nil, metrics, nil
	}
	if k == 1 {
		metrics.InitialCandidates = verts
		metrics.MaxDepth = 1
		return true, []uint32{0}, metrics, nil
	}

	words := (verts + 63) / 64
	var picked []uint32
	s := inspectSolver{
		bkSolver: bkSolver{
			rows:    bmg.BitMap,
			pPool:   make([]uint64, uint64(k)*uint64(words)),
			xPool:   make([]uint64, uint64(k)*uint64(words)),
			cPool:   make([]uint64, uint64(k)*uint64(words)),
			current: make([]uint32, k),
			words:   words,
			verts:   verts,
			k:       k,
			out:     &picked,
			ctx:     ctx,
		},
	}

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
	s.metrics.InitialCandidates = pCount

	if pCount < k {
		s.metrics.BranchesPruned++
		return false, nil, s.metrics, nil
	}

	ok, err := s.searchInspect(0, pCount)
	return ok, picked, s.metrics, err
}

// InspectV2 mirrors SolverV2 while collecting internal branching metrics.
func InspectV2(ctx context.Context, g graph.Graph, k uint32) (bool, []uint32, InspectMetrics, error) {
	var metrics InspectMetrics
	if err := ctx.Err(); err != nil {
		return false, nil, metrics, err
	}
	if g == nil {
		return false, nil, metrics, fmt.Errorf("Graph cannot be nil")
	}

	verts := g.Vertices()
	if verts == 0 {
		return false, nil, metrics, fmt.Errorf("Graph must have at least 1 vertex")
	}
	if k == 0 {
		return false, nil, metrics, fmt.Errorf("Target clique size k must be at least 1")
	}

	bmg, err := graph.ToBitMap(g)
	if err != nil {
		return false, nil, metrics, err
	}
	if err := bmg.Validate(); err != nil {
		return false, nil, metrics, err
	}

	if k > verts {
		return false, nil, metrics, nil
	}
	if k == 1 {
		metrics.InitialCandidates = verts
		metrics.MaxDepth = 1
		return true, []uint32{0}, metrics, nil
	}

	words := (verts + 63) / 64
	order, alive := kCoreDegeneracyOrder(bmg.BitMap, verts, words, k-1)
	metrics.InitialCandidates = uint32(len(order))
	if uint32(len(order)) < k {
		metrics.BranchesPruned++
		return false, nil, metrics, nil
	}

	var picked []uint32
	s := inspectSolver{
		bkSolver: bkSolver{
			rows:    bmg.BitMap,
			pPool:   make([]uint64, uint64(k)*uint64(words)),
			xPool:   make([]uint64, uint64(k)*uint64(words)),
			cPool:   make([]uint64, uint64(k)*uint64(words)),
			current: make([]uint32, k),
			words:   words,
			verts:   verts,
			k:       k,
			out:     &picked,
			ctx:     ctx,
		},
		metrics: metrics,
	}

	after := alive
	before := make([]uint64, words)
	nextP := s.pAt(1)
	nextX := s.xAt(1)
	need := k - 1
	remaining := uint32(len(order))

	for _, v := range order {
		if err := ctx.Err(); err != nil {
			return false, nil, s.metrics, err
		}
		if remaining < k {
			s.metrics.BranchesPruned++
			return false, nil, s.metrics, nil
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
			if s.metrics.MaxDepth < 1 {
				s.metrics.MaxDepth = 1
			}
			if ok, err := s.searchInspect(1, nextPCount); err != nil || ok {
				return ok, picked, s.metrics, err
			}
		} else {
			s.metrics.BranchesPruned++
		}

		before[wIdx] |= bit
	}

	return false, nil, s.metrics, nil
}

func (s *inspectSolver) searchInspect(depth, pCount uint32) (bool, error) {
	s.metrics.RecursiveCalls++
	if depth > s.metrics.MaxDepth {
		s.metrics.MaxDepth = depth
	}

	if depth+pCount < s.k {
		s.metrics.BranchesPruned++
		return false, nil
	}

	if depth == s.k-1 {
		p := s.pAt(depth)
		for w, word := range p {
			if word != 0 {
				v := uint32(w)*64 + uint32(bits.TrailingZeros64(word))
				s.current[depth] = v
				s.metrics.MaxDepth = s.k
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
	if s.steps&0xFFF == 0 {
		if err := s.ctx.Err(); err != nil {
			return false, err
		}
	}

	p := s.pAt(depth)
	x := s.xAt(depth)

	pivot := s.choosePivot(p, x)
	s.metrics.PivotsChosen++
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
				if ok, err := s.searchInspect(depth+1, nextPCount); err != nil || ok {
					return ok, err
				}
			} else {
				s.metrics.BranchesPruned++
			}

			p[w] &^= bit
			x[w] |= bit
			pCount--
			if depth+pCount < s.k {
				s.metrics.BranchesPruned++
				return false, nil
			}
		}
	}

	return false, nil
}
