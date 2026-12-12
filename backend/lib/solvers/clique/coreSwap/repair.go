package coreswap

import (
	"context"
	"math/bits"
)

// Maximum number of 1-swap repair iterations attempted when Phase 2 greedy stalls below k.
const MAX_REPAIR_STEPS = 64

// Number of repair iterations a swapped-out vertex stays forbidden from re-entering the clique.
const TABU_TENURE = 7

// Phase 3 local repair: starting from a valid clique `clique` of size < `k`, repeatedly:
//  1. Extends `clique` with any vertex in `alive` adjacent to all current members.
//  2. If still below `k`, performs a 1-swap replacing one member with a non-tabu 1-missing vertex
//     (a vertex in `alive \ clique` adjacent to all members except that single blocker).
//
// Preserves the clique invariant at every step, so returning `true` guarantees a valid k-clique.
func repairClique(
	ctx context.Context,
	rows, alive []uint64,
	coreDeg []uint32,
	verts, words, k uint32,
	clique []uint32,
) ([]uint32, bool, error) {
	if uint32(len(clique)) == 0 {
		return clique, false, nil
	}

	inClique := make([]uint64, words)
	for _, v := range clique {
		inClique[v/64] |= uint64(1) << (v % 64)
	}

	cands := make([]uint64, words)
	tabuUntil := make([]int, verts)
	swapCount := make([]uint32, verts)

	for step := 1; step <= MAX_REPAIR_STEPS; step++ {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		if statsOn {
			stats.RepairSteps++
		}

		// Recompute common neighbors of the current clique inside `alive \ clique`.
		candCount := commonNeighbors(rows, alive, inClique, words, clique, cands)

		// Greedily extend whenever common neighbors exist.
		for uint32(len(clique)) < k && candCount > 0 {
			best := pickBestCandidate(rows, cands, coreDeg, words)
			clique = append(clique, best)
			inClique[best/64] |= uint64(1) << (best % 64)

			if uint32(len(clique)) == k {
				return clique, true, nil
			}

			bestBase := uint64(best) * uint64(words)
			candCount = 0
			for i := range words {
				inter := cands[i] & rows[bestBase+uint64(i)] &^ inClique[i]
				cands[i] = inter
				candCount += uint32(bits.OnesCount64(inter))
			}
		}

		if uint32(len(clique)) >= k {
			return clique[:k], true, nil
		}

		// Search for the best non-tabu 1-missing vertex `u` in `alive \ inClique`.
		foundSwap := false
		var bestU uint32
		var bestBlocker int
		var bestSwaps uint32
		var bestDeg uint32

		for w := range words {
			word := alive[w] &^ inClique[w]
			for word != 0 {
				b := uint32(bits.TrailingZeros64(word))
				u := w*64 + b
				word &= word - 1

				blockerIdx, ok := findSingleBlocker(rows, words, u, clique)
				if !ok {
					continue
				}

				if tabuUntil[u] > step && !swapUnlocksCompletion(rows, alive, inClique, words, u, blockerIdx, clique, k) {
					continue
				}

				// Prefer less frequently swapped vertices (diversification), breaking ties by higher core degree.
				if !foundSwap ||
					swapCount[u] < bestSwaps ||
					(swapCount[u] == bestSwaps && coreDeg[u] > bestDeg) {
					foundSwap = true
					bestU = u
					bestBlocker = blockerIdx
					bestSwaps = swapCount[u]
					bestDeg = coreDeg[u]
				}
			}
		}

		if !foundSwap {
			return clique, false, nil
		}

		// Apply 1-swap: evict blocker into tabu list and insert `bestU`.
		evicted := clique[bestBlocker]
		inClique[evicted/64] &^= uint64(1) << (evicted % 64)
		tabuUntil[evicted] = step + TABU_TENURE

		clique[bestBlocker] = bestU
		inClique[bestU/64] |= uint64(1) << (bestU % 64)
		swapCount[bestU]++
		if statsOn {
			stats.SwapsApplied++
		}
	}

	return clique, false, nil
}

// Writes into `cands` the bitset of vertices in `alive \ inClique` adjacent to every vertex in `clique`,
// and returns the number of such candidates.
func commonNeighbors(rows, alive, inClique []uint64, words uint32, clique []uint32, cands []uint64) uint32 {
	for i := range words {
		cands[i] = alive[i] &^ inClique[i]
	}

	for _, m := range clique {
		mBase := uint64(m) * uint64(words)
		for i := range words {
			cands[i] &= rows[mBase+uint64(i)]
		}
	}

	var count uint32
	for i := range words {
		count += uint32(bits.OnesCount64(cands[i]))
	}
	return count
}

// Selects the vertex in `cands` maximizing common-neighbor support inside `cands`, breaking ties by `coreDeg`.
func pickBestCandidate(rows, cands []uint64, coreDeg []uint32, words uint32) uint32 {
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

	return best
}

// Reports whether `u` is adjacent to every member of `clique` except exactly one,
// returning the index of that single blocker in `clique`.
func findSingleBlocker(rows []uint64, words, u uint32, clique []uint32) (int, bool) {
	uBase := uint64(u) * uint64(words)
	missing := 0
	blockerIdx := -1

	for idx, m := range clique {
		if rows[uBase+uint64(m/64)]&(uint64(1)<<(m%64)) == 0 {
			missing++
			if missing > 1 {
				return -1, false
			}
			blockerIdx = idx
		}
	}

	return blockerIdx, missing == 1
}

// Aspiration criterion: reports whether replacing `clique[blockerIdx]` with `u` leaves a clique
// of size `k-1` that can immediately extend to size `k` using a common neighbor in `alive \ inClique`.
func swapUnlocksCompletion(
	rows, alive, inClique []uint64,
	words, u uint32,
	blockerIdx int,
	clique []uint32,
	k uint32,
) bool {
	if uint32(len(clique)) != k-1 {
		return false
	}

	uBase := uint64(u) * uint64(words)
	uBit := uint64(1) << (u % 64)
	for w := range words {
		cand := alive[w] &^ inClique[w] & rows[uBase+uint64(w)]
		if w == u/64 {
			cand &^= uBit
		}
		if cand == 0 {
			continue
		}
		for idx, m := range clique {
			if idx == blockerIdx {
				continue
			}
			cand &= rows[uint64(m)*uint64(words)+uint64(w)]
		}
		if cand != 0 {
			return true
		}
	}
	return false
}
