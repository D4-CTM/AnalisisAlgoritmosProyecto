package coreswap

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/bits"
	"slices"
)

// GreedyStep records one vertex addition during Phase 2 greedy construction.
type GreedyStep struct {
	Step       int      `json:"step"`
	Chosen     uint32   `json:"chosen"`
	Support    int      `json:"support"`
	Clique     []uint32 `json:"clique"`
	Candidates []uint32 `json:"candidates"`
}

// RepairStep records one 1-swap repair step and any immediate extension applied in Phase 3.
type RepairStep struct {
	Step        int      `json:"step"`
	Evicted     uint32   `json:"evicted"`
	Inserted    uint32   `json:"inserted"`
	Aspiration  bool     `json:"aspiration"`
	Tabu        []uint32 `json:"tabu"`
	CliqueAfter []uint32 `json:"cliqueAfter"`
	ExtendedTo  []uint32 `json:"extendedTo"`
}

// TraceResult captures a complete, structured execution trace of CoreSwap v1 across all phases.
type TraceResult struct {
	Vertices       uint32       `json:"vertices"`
	Edges          uint32       `json:"edges"`
	K              uint32       `json:"k"`
	InitialDegrees []uint32     `json:"initialDegrees"`
	CorePruned     []uint32     `json:"corePruned"`
	CoreAlive      []uint32     `json:"coreAlive"`
	CoreDegrees    []uint32     `json:"coreDegrees"`
	TriangleScores []uint32     `json:"triangleScores"`
	OrderedSeeds   []uint32     `json:"orderedSeeds"`
	ColorClasses   [][]uint32   `json:"colorClasses"`
	ColorsUsed     uint32       `json:"colorsUsed"`
	SeedsTried     uint32       `json:"seedsTried"`
	BestGreedySize uint32       `json:"bestGreedySize"`
	WinningSeed    uint32       `json:"winningSeed"`
	GreedySteps    []GreedyStep `json:"greedySteps"`
	RepairSteps    []RepairStep `json:"repairSteps"`
	Phase          string       `json:"phase"`
	Found          bool         `json:"found"`
	Clique         []uint32     `json:"clique"`
}

// TraceV1 executes the exact CoreSwap v1 algorithm on `g` for target clique size `k` and returns
// a step-by-step trace of every phase without modifying or slowing down `SolverV1`.
func TraceV1(ctx context.Context, g graph.Graph, k uint32) (TraceResult, error) {
	var res TraceResult
	if err := ctx.Err(); err != nil {
		return res, err
	}

	if g == nil {
		return res, fmt.Errorf("Graph cannot be nil")
	}

	verts := g.Vertices()
	if verts == 0 {
		return res, fmt.Errorf("Graph must have at least 1 vertex")
	}

	if k == 0 {
		return res, fmt.Errorf("Target clique size k must be at least 1")
	}

	bmg, err := graph.ToBitMap(g)
	if err != nil {
		return res, err
	}

	if err := bmg.Validate(); err != nil {
		return res, err
	}

	words := (verts + 63) / 64
	initialDeg := computeDegrees(bmg.BitMap, verts, words)

	res = TraceResult{
		Vertices:       verts,
		Edges:          g.Edges(),
		K:              k,
		InitialDegrees: initialDeg,
		CorePruned:     []uint32{},
		CoreAlive:      []uint32{},
		CoreDegrees:    make([]uint32, verts),
		TriangleScores: make([]uint32, verts),
		OrderedSeeds:   []uint32{},
		ColorClasses:   [][]uint32{},
		GreedySteps:    []GreedyStep{},
		RepairSteps:    []RepairStep{},
		Clique:         []uint32{},
	}

	if k > verts {
		res.Phase = "trivial"
		res.Found = false
		return res, nil
	}

	if k == 1 {
		res.Phase = "trivial"
		res.Found = true
		res.Clique = []uint32{0}
		return res, nil
	}

	// Phase 1a: cascading (k-1)-core pruning.
	alive, coreDeg, aliveCount, pruned := peelKCoreTrace(bmg.BitMap, verts, words, k-1)
	res.CorePruned = pruned
	res.CoreAlive = bitsetToSlice(alive, words)
	res.CoreDegrees = coreDeg
	res.Phase = "kcore"
	if aliveCount < k {
		res.Found = false
		return res, nil
	}

	// Triangle participation scoring and seed ordering.
	triScore := make([]uint32, verts)
	if k >= 3 {
		countCoreTriangles(bmg.BitMap, alive, words, verts, triScore)
	}
	res.TriangleScores = triScore

	seeds := slices.Clone(res.CoreAlive)
	slices.SortFunc(seeds, func(a, b uint32) int {
		if triScore[a] != triScore[b] {
			if triScore[a] > triScore[b] {
				return -1
			}
			return 1
		}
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
	res.OrderedSeeds = slices.Clone(seeds)

	// Phase 1b: dual-order greedy bit-parallel coloring upper bound.
	colorsUsed, colorClasses := greedyColorClasses(bmg.BitMap, seeds, words, verts)
	if colorsUsed >= k {
		degOrder := slices.Clone(seeds)
		slices.SortFunc(degOrder, func(a, b uint32) int {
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
		if degColors, degClasses := greedyColorClasses(bmg.BitMap, degOrder, words, verts); degColors < colorsUsed {
			colorsUsed = degColors
			colorClasses = degClasses
		}
	}
	res.ColorsUsed = colorsUsed
	res.ColorClasses = colorClasses
	if colorsUsed < k {
		res.Phase = "coloring"
		res.Found = false
		return res, nil
	}

	// Phase 2: multi-start greedy construction by common-neighbor support.
	starts := min(uint32(len(seeds)), MAX_STARTS)
	cands := make([]uint64, words)
	picked := make([]uint32, 0, k)
	bestClique := make([]uint32, 0, k)
	var bestSeed uint32
	var bestSteps []GreedyStep

	res.Phase = "greedy"
	for i := range starts {
		if err := ctx.Err(); err != nil {
			return TraceResult{}, err
		}

		res.SeedsTried = i + 1
		seed := seeds[i]
		var steps []GreedyStep
		picked, steps = buildGreedyTrace(bmg.BitMap, alive, coreDeg, words, seed, k, cands, picked[:0])
		if uint32(len(picked)) == k {
			res.BestGreedySize = k
			res.WinningSeed = seed
			res.GreedySteps = steps
			res.Found = true
			res.Clique = slices.Clone(picked)
			return res, nil
		}
		if len(picked) > len(bestClique) {
			bestClique = append(bestClique[:0], picked...)
			res.BestGreedySize = uint32(len(bestClique))
			bestSeed = seed
			bestSteps = steps
		}
	}

	res.WinningSeed = bestSeed
	if bestSteps != nil {
		res.GreedySteps = bestSteps
	}

	// Phase 3: bounded 1-swap local repair with tabu memory and aspiration.
	res.Phase = "repair"
	repaired, repairSteps, ok, err := repairCliqueTrace(ctx, bmg.BitMap, alive, coreDeg, verts, words, k, bestClique)
	if err != nil {
		return TraceResult{}, err
	}
	res.RepairSteps = repairSteps
	if ok {
		res.Found = true
		res.Clique = slices.Clone(repaired)
		return res, nil
	}

	res.Found = false
	return res, nil
}

func computeDegrees(rows []uint64, verts, words uint32) []uint32 {
	deg := make([]uint32, verts)
	for v := range verts {
		var d uint32
		base := uint64(v) * uint64(words)
		for i := range words {
			d += uint32(bits.OnesCount64(rows[base+uint64(i)]))
		}
		deg[v] = d
	}
	return deg
}

func bitsetToSlice(bs []uint64, words uint32) []uint32 {
	out := []uint32{}
	for w := range words {
		word := bs[w]
		for word != 0 {
			b := uint32(bits.TrailingZeros64(word))
			out = append(out, w*64+b)
			word &= word - 1
		}
	}
	return out
}

func peelKCoreTrace(rows []uint64, verts, words, minDeg uint32) ([]uint64, []uint32, uint32, []uint32) {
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

	return alive, deg, aliveCount, queue
}

func greedyColorClasses(rows []uint64, order []uint32, words, maxVerts uint32) (uint32, [][]uint32) {
	colorBits := make([]uint64, uint64(maxVerts)*uint64(words))
	classes := make([][]uint32, 0)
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
				classes[c] = append(classes[c], v)
				placed = true
				break
			}
		}

		if !placed {
			cBase := uint64(colorsUsed) * uint64(words)
			colorBits[cBase+uint64(v/64)] |= uint64(1) << (v % 64)
			classes = append(classes, []uint32{v})
			colorsUsed++
		}
	}

	return colorsUsed, classes
}

func buildGreedyTrace(
	rows, alive []uint64,
	coreDeg []uint32,
	words, seed, k uint32,
	cands []uint64,
	picked []uint32,
) ([]uint32, []GreedyStep) {
	steps := make([]GreedyStep, 0, k)
	picked = append(picked, seed)

	seedBase := uint64(seed) * uint64(words)
	var candCount uint32
	for i := range words {
		inter := alive[i] & rows[seedBase+uint64(i)]
		cands[i] = inter
		candCount += uint32(bits.OnesCount64(inter))
	}

	steps = append(steps, GreedyStep{
		Step:       1,
		Chosen:     seed,
		Support:    int(candCount),
		Clique:     slices.Clone(picked),
		Candidates: bitsetToSlice(cands, words),
	})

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

		steps = append(steps, GreedyStep{
			Step:       len(steps) + 1,
			Chosen:     best,
			Support:    bestSupport,
			Clique:     slices.Clone(picked),
			Candidates: bitsetToSlice(cands, words),
		})
	}

	return picked, steps
}

func repairCliqueTrace(
	ctx context.Context,
	rows, alive []uint64,
	coreDeg []uint32,
	verts, words, k uint32,
	clique []uint32,
) ([]uint32, []RepairStep, bool, error) {
	repairSteps := []RepairStep{}
	if uint32(len(clique)) == 0 {
		return clique, repairSteps, false, nil
	}

	clique = slices.Clone(clique)
	inClique := make([]uint64, words)
	for _, v := range clique {
		inClique[v/64] |= uint64(1) << (v % 64)
	}

	cands := make([]uint64, words)
	tabuUntil := make([]int, verts)
	swapCount := make([]uint32, verts)

	for step := 1; step <= MAX_REPAIR_STEPS; step++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, false, err
		}

		candCount := commonNeighbors(rows, alive, inClique, words, clique, cands)

		for uint32(len(clique)) < k && candCount > 0 {
			best := pickBestCandidate(rows, cands, coreDeg, words)
			clique = append(clique, best)
			inClique[best/64] |= uint64(1) << (best % 64)

			if uint32(len(clique)) == k {
				if len(repairSteps) > 0 {
					repairSteps[len(repairSteps)-1].ExtendedTo = slices.Clone(clique)
				}
				return clique, repairSteps, true, nil
			}

			bestBase := uint64(best) * uint64(words)
			candCount = 0
			for i := range words {
				inter := cands[i] & rows[bestBase+uint64(i)] &^ inClique[i]
				cands[i] = inter
				candCount += uint32(bits.OnesCount64(inter))
			}
		}

		if len(repairSteps) > 0 {
			repairSteps[len(repairSteps)-1].ExtendedTo = slices.Clone(clique)
		}

		if uint32(len(clique)) >= k {
			return clique[:k], repairSteps, true, nil
		}

		foundSwap := false
		var bestU uint32
		var bestBlocker int
		var bestSwaps uint32
		var bestDeg uint32
		bestAspiration := false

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

				usedAspiration := false
				if tabuUntil[u] > step {
					if !swapUnlocksCompletion(rows, alive, inClique, words, u, blockerIdx, clique, k) {
						continue
					}
					usedAspiration = true
				}

				if !foundSwap ||
					swapCount[u] < bestSwaps ||
					(swapCount[u] == bestSwaps && coreDeg[u] > bestDeg) {
					foundSwap = true
					bestU = u
					bestBlocker = blockerIdx
					bestSwaps = swapCount[u]
					bestDeg = coreDeg[u]
					bestAspiration = usedAspiration
				}
			}
		}

		if !foundSwap {
			return clique, repairSteps, false, nil
		}

		evicted := clique[bestBlocker]
		inClique[evicted/64] &^= uint64(1) << (evicted % 64)
		tabuUntil[evicted] = step + TABU_TENURE

		clique[bestBlocker] = bestU
		inClique[bestU/64] |= uint64(1) << (bestU % 64)
		swapCount[bestU]++

		activeTabu := []uint32{}
		for v := range verts {
			if tabuUntil[v] > step {
				activeTabu = append(activeTabu, v)
			}
		}

		after := slices.Clone(clique)
		repairSteps = append(repairSteps, RepairStep{
			Step:        len(repairSteps) + 1,
			Evicted:     evicted,
			Inserted:    bestU,
			Aspiration:  bestAspiration,
			Tabu:        activeTabu,
			CliqueAfter: after,
			ExtendedTo:  slices.Clone(after),
		})
	}

	return clique, repairSteps, false, nil
}
