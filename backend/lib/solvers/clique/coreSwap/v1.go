package coreswap

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/bits"
	"slices"
)

// Maximum number of high-degree core seeds tried during Phase 2 greedy construction.
// Keeps the heuristic strictly polynomial in n even on large graphs.
const MAX_STARTS uint32 = 32

// Heuristic k-clique solver combining:
//   - Phase 1a: cascading (k-1)-core pruning (exact "no" proof when fewer than k vertices survive).
//   - Phase 1b: greedy bit-parallel graph coloring upper bound (exact "no" proof when < k colors suffice).
//   - Phase 2: multi-start greedy construction guided by common-neighbor support over BitMapGraph.
//   - Phase 3: bounded 1-swap local repair with tabu memory and aspiration when Phase 2 stalls below k.
//
// Returns `true` only when a valid k-clique is constructed (zero false positives).
// `false` means no k-clique was found (or proven impossible by Phase 1).
// When `out` is non-nil and a k-clique is found, `*out` is filled with the `k` vertex indices.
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

	// Phase 1: cascading (k-1)-core pruning.
	alive, coreDeg, aliveCount := peelKCore(bmg.BitMap, verts, words, k-1)
	if statsOn {
		stats.CoreAlive = aliveCount
		stats.Phase = "kcore"
	}
	if aliveCount < k {
		return false, nil
	}

	// Order surviving core vertices by descending core degree for multi-start seeding and coloring.
	seeds := make([]uint32, 0, aliveCount)
	for w := range words {
		word := alive[w]
		for word != 0 {
			b := uint32(bits.TrailingZeros64(word))
			seeds = append(seeds, w*64+b)
			word &= word - 1
		}
	}
	slices.SortFunc(seeds, func(a, b uint32) int {
		if coreDeg[a] != coreDeg[b] {
			if coreDeg[a] > coreDeg[b] {
				return -1
			}
			return 1
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})

	// Phase 1b: greedy bit-parallel coloring bound over the surviving core.
	// By the pigeonhole principle, if the core can be colored with fewer than k colors,
	// no k-clique can exist (each member of a k-clique needs a distinct color).
	colorsUsed := greedyColorCount(bmg.BitMap, seeds, words, k)
	if statsOn {
		stats.ColorsUsed = colorsUsed
	}
	if colorsUsed < k {
		if statsOn {
			stats.Phase = "coloring"
		}
		return false, nil
	}

	starts := min(uint32(len(seeds)), MAX_STARTS)
	cands := make([]uint64, words)
	picked := make([]uint32, 0, k)
	bestClique := make([]uint32, 0, k)

	// Phase 2: greedy construction by common-neighbor support.
	if statsOn {
		stats.Phase = "greedy"
	}
	for i := range starts {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		if statsOn {
			stats.SeedsTried++
		}
		seed := seeds[i]
		picked = buildGreedy(bmg.BitMap, alive, coreDeg, words, seed, k, cands, picked[:0])
		if uint32(len(picked)) == k {
			if statsOn {
				stats.BestGreedy = k
			}
			if out != nil {
				res := make([]uint32, k)
				copy(res, picked)
				*out = res
			}
			return true, nil
		}
		if len(picked) > len(bestClique) {
			bestClique = append(bestClique[:0], picked...)
			if statsOn {
				stats.BestGreedy = uint32(len(bestClique))
			}
		}
	}

	// Phase 3: bounded 1-swap local repair starting from the largest greedy clique found.
	if statsOn {
		stats.Phase = "repair"
	}
	repaired, ok, err := repairClique(ctx, bmg.BitMap, alive, coreDeg, verts, words, k, bestClique)
	if err != nil {
		return false, err
	}
	if ok {
		if out != nil {
			res := make([]uint32, k)
			copy(res, repaired)
			*out = res
		}
		return true, nil
	}

	return false, nil
}

// Removes all vertices with degree < `minDeg` in cascade and returns the surviving
// membership bitset, each vertex's degree within the core, and the surviving count.
func peelKCore(rows []uint64, verts, words, minDeg uint32) ([]uint64, []uint32, uint32) {
	deg := make([]uint32, verts)
	alive := make([]uint64, words)
	queue := make([]uint32, 0, verts)

	for v := range verts {
		var d uint32
		base := uint64(v) * uint64(words)
		for i := range words {
			d += uint32(bits.OnesCount64(rows[base+uint64(i)]))
		}
		deg[v] = d
		if d < minDeg {
			queue = append(queue, v)
		} else {
			alive[v/64] |= uint64(1) << (v % 64)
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

	return alive, deg, aliveCount
}

// Greedily colors `order` using bitsets, stopping early as soon as `k` colors are needed
// (since reaching `k` colors already fails to rule out a k-clique).
func greedyColorCount(rows []uint64, order []uint32, words, k uint32) uint32 {
	// Store at most k-1 color classes flatly; once a vertex conflicts with all k-1 classes, return k.
	colorBits := make([]uint64, uint64(k-1)*uint64(words))
	var colorsUsed uint32

	for _, v := range order {
		vBase := uint64(v) * uint64(words)
		placed := false
		for c := range colorsUsed {
			cBase := uint64(c) * uint64(words)
			conflict := false
			for w := range words {
				if colorBits[cBase+uint64(w)]&rows[vBase+uint64(w)] != 0 {
					conflict = true
					break
				}
			}
			if !conflict {
				colorBits[cBase+uint64(v/64)] |= uint64(1) << (v % 64)
				placed = true
				break
			}
		}

		if !placed {
			if colorsUsed == k-1 {
				return k
			}
			cBase := uint64(colorsUsed) * uint64(words)
			colorBits[cBase+uint64(v/64)] |= uint64(1) << (v % 64)
			colorsUsed++
		}
	}

	return colorsUsed
}

// Greedily grows a clique starting from `seed`, repeatedly selecting the candidate `v`
// in `cands` that maximizes common-neighbor support `|cands ∩ N(v)|` (breaking ties by `coreDeg`).
func buildGreedy(
	rows, alive []uint64,
	coreDeg []uint32,
	words, seed, k uint32,
	cands []uint64,
	picked []uint32,
) []uint32 {
	picked = append(picked, seed)

	seedBase := uint64(seed) * uint64(words)
	var candCount uint32
	for i := range words {
		inter := alive[i] & rows[seedBase+uint64(i)]
		cands[i] = inter
		candCount += uint32(bits.OnesCount64(inter))
	}

	for uint32(len(picked)) < k && candCount >= k-uint32(len(picked)) {
		var best uint32
		bestSupport := -1
		var bestDeg uint32

		for w := range words {
			word := cands[w]
			for word != 0 {
				b := uint32(bits.TrailingZeros64(word))
				v := w*64 + b
				word &= word - 1

				vBase := uint64(v) * uint64(words)
				support := 0
				for i := range words {
					support += bits.OnesCount64(cands[i] & rows[vBase+uint64(i)])
				}

				if support > bestSupport || (support == bestSupport && coreDeg[v] > bestDeg) {
					bestSupport = support
					bestDeg = coreDeg[v]
					best = v
				}
			}
		}

		picked = append(picked, best)
		bestBase := uint64(best) * uint64(words)
		candCount = 0
		for i := range words {
			inter := cands[i] & rows[bestBase+uint64(i)]
			cands[i] = inter
			candCount += uint32(bits.OnesCount64(inter))
		}
	}

	return picked
}
