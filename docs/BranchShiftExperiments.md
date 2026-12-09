# Branch Shift: the experiments

A log of how [Branch Shift](BranchShift.md) grew from V1 to V8: what each change tried to fix, how, what it measured, and whether it stayed. It was an experiment more than a plan. The question behind it was **how much of a Hamiltonian cycle search a polynomial stage can do, so the exponential part has less left to do**.

All results are from 2026-12-08 and 2026-12-09, on three datasets:

- **v1Default** and **v1Sparse:** the generated datasets in `docs/benchmark/`. Half are random graphs, and half are graphs with a planted cycle (`hamiltonian`). Brute force gives the ground truth. v1Sparse has 1,718 Hamiltonian graphs and 282 without a cycle.
- **FHCP:** the 1,001 graphs of the Flinders Hamiltonian Cycle Problem challenge set. Every one is Hamiltonian, most have 1,000 to 7,000 vertices, and 406 are cubic (every vertex has degree 3). They are built to defeat heuristics.

Percentages are "cycles found out of the graphs that have one". No version ever claimed a cycle that doesn't exist. Every `false` that isn't a proof (cuts, forcing) is a miss, and the tables count those misses.

## Summary

| Step | Tried to fix | v1Sparse random | v1Sparse planted | v1Sparse "no" proved | FHCP found | FHCP slowest run | Kept |
| --- | --- | --- | --- | --- | --- | --- | --- |
| V1: walk | (baseline) | 78.4% | | | 0 | | Yes, as V1 |
| V2: window repair | Vertices the walk can't place | 81.6% | | | 0 | | Yes, as V2 |
| V3: 2-vertex cuts | Graphs made of loosely joined parts | 82.5% | 98.1%* | 58 of 282 | 0 | | Yes |
| V4: Warnsdorff DFS | The line starts short | 89.9% | 89.8% | | 8 | 1.01 s | Yes |
| V5a: free lines, P stage | Only the line could grow; the head was pinned | 90.9% | 91.4% | | 11 | 0.36 s | Yes |
| V5b: NP stage (`closeSeam`, `mergeWindow`) | Lines P can't merge or close | 94.4% | 95.8% | | 11 | 4.21 s | `closeSeam` only |
| V5c: closing by rotations | Complete lines that don't close | 98.3% | 99.6% | | 23 | 30 s (2 timeouts) | Yes |
| V5d: caps | V5c's long runs | 98.3% | 99.6% | | 12 | 0.41 s | Rotation cap only |
| V6: propagation | No "no" answers; sparse graphs | 99.3% | 99.6% | 272 of 282 | 15 | 2.03 s | Yes |
| V7: edge probes | Cubic graphs give forcing no start | | | | 17 of 880† | 14 s | **Dropped** |
| V8: simplified | Too many layers | 99.1% | 99.5% | 272 of 282 | 15 | 0.47 s | New |

\* Inflated: V1–V3 walk from vertex 0, and the planted cycle is always 0 → 1 → … → n−1. V4's Warnsdorff tree removes that bias.
† The run was stopped at 880 of 1,001 graphs.

On v1Default (denser graphs), V1, V2 and V3 found 92.4%, 98.9% and 99.4% of the random cycles.

## V1: the walk

**The idea:** build a DFS tree from vertex 0 and treat the root's branch as the **line**. Grow it by taking stretches of other branches (`TryMove`), hanging branches under the tail (`Hang`), and rotating the tail (`RotateTail`, a Pósa rotation). Close it when the tail touches the root. Before any of that, a cut vertex is a real "no".

**Result:** 92.4% on v1Default, 78.4% on v1Sparse, and nothing on FHCP. The line stalls with vertices it can't reach by single moves.

## V2: window repair and closing window

**Tried to fix:** a vertex off the line whose line neighbours are close together, but where placing it needs several line edges changed at once.

**How:** an exact search (`hamiltonianPath` in `NPSolver.go`) over the line stretch between the vertex's neighbours, plus the vertex itself, up to `MAX_WINDOW` = 12 vertices. `Splice` puts the new path on the line. `closeWindow` uses the same search to rewire a complete line's last stretch so it ends next to the root.

**Result:** 92.4% → 98.9% on v1Default, 78.4% → 81.6% on v1Sparse, and still nothing on FHCP. There, 93% of the vertices off the line have no neighbour on it at all, so no window can reach them.

## V3: 2-vertex cuts

**Tried to fix:** graphs made of parts joined through only two vertices, which also gives a real "no" when a cut leaves 3 or more parts.

**How:** `CutPair()` (Low1/Low2 on the DFS tree) finds a cut {a, b}.
- **3 or more sides:** no cycle can exist, a real "no" (`tough`).
- **2 sides:** each side becomes a piece made of the side, a, b, and a dummy vertex joined only to a and b. Each piece is solved on its own, and the graph has a cycle only if both pieces do.

**Result:** 99.4% on v1Default and 82.5% on v1Sparse, with 58 of the 282 v1Sparse graphs without a cycle proved "no". Still nothing on FHCP.

## V4: Warnsdorff DFS

**Tried to fix:** on FHCP, the DFS line started with 1–2% of the graph.

**How:** `RunWarnsdorff` always continues the DFS to the unvisited neighbour with the fewest unvisited neighbours (Warnsdorff's rule), so the tree leaves fewer stranded vertices.

**Result:**
- **v1Sparse:** 89.9% on random graphs. On planted graphs it went from 98.1% (V3's figure, inflated by the bias) to 89.8%, which is the honest number.
- **FHCP:** 8 found, all dense graphs. The line now starts at 13% of the graph, and 35 graphs reach a complete line that doesn't close.

**Diagnosis:** the merge stalls because only the line takes, branches never merge with each other, and the head is pinned to the root.

## V5a: free lines and the P stage

**Tried to fix:** that diagnosis.

**How:** every branch of the tree becomes a **line**, a plain path with no parent, so both of its ends are free. A `cover` keeps the lines. The P stage (`pStage`) merges them:
- **The main (longest) line:** joins another line end to end, takes a stretch of another line, or extends into the middle of one.
- **The other lines:** join each other, or insert themselves whole between two consecutive vertices of another line.
- **Rotations:** when nothing merges, a line rotates its ends.

**Result:**
- **v1Sparse:** 90.9% and 91.4%. **146 of the 151 misses ended `open`:** one line through every vertex, whose ends don't touch.
- **FHCP:** 11 found, and the slowest run dropped from 1.01 s to 0.36 s. The main line now covers far more of the graph (51–97% depending on size, against V4's 26–89%), but 909 graphs end `stuck` with a median of 26 lines left.

**Verdict:** the biggest single step. P alone beat V4 with its windows, and it was faster.

## V5b: the NP stage

**Tried to fix:** what P left: lines it can't merge, and complete lines it can't close.

**How:**
- **`closeSeam`:** an exact window around the seam of an open line, covering the last few and the first few vertices.
- **`mergeWindow`:** an exact window between the main line and a piece of another line. `longestPath` keeps the path that takes in the most of the piece.

After each NP success, the P stage runs again.

**Result:**
- **v1Sparse:** 94.4% and 95.8%.
- **FHCP:** still 11. `mergeWindow` merged lines in 252 graphs (608 merges, the main line about 21 vertices longer on average), but not one more graph closed. `closeSeam` closed none of the 84 open graphs.
- **Cost:** the slowest run went from 0.36 s to 4.21 s, and one FHCP graph ran 67,489 exact searches.

**Verdict:** `closeSeam` stays. It's cheap (about 55 searches at most) and gained on v1Sparse. **`mergeWindow` was dropped:** it gained nothing on FHCP, at most a handful of v1Sparse graphs depended on it (only 5 ended with more than one line), and it was where the thousands of exact searches came from.

## V5c: closing by rotations

**Tried to fix:** the `open` lines, which were most v1Sparse misses and 84 FHCP graphs.

**How:** `tryRotate` moved greedily, one end at a time. `closeByRotations` searches the whole tree of rotations instead:
1. A breadth-first search finds every tail the line can rotate to with its head fixed.
2. For each of those lines, the same search runs at the head with that tail fixed.
3. Any line whose two ends touch is a cycle.

It's polynomial, but O(n³Δ), because every line is copied.

**Result:** 98.3% and 99.6% on v1Sparse, and **23 on FHCP**, the best FHCP count of the whole experiment. But the slowest FHCP run hit 30 s, 2 graphs timed out, and the total went from about 2 to 6 minutes. The cost lands on the searches that **fail**: they try every tail and every head.

## V5d: caps

**Tried to fix:** V5c's long runs, and V5b's thousands of searches.

**How:**
- `MAX_ROTATION_TAILS` = 64 tails at each level of `closeByRotations`.
- `MAX_NP_TRIES` = 2,000 exact searches per cover.

**Result:** FHCP took 0.5 minutes in total, the slowest run was 0.41 s, and nothing timed out. But it **found 12 instead of 23**: 11 of the 12 rotation closes needed more than 64 tails. Uncapped, 9 of those 11 had closed in under 0.25 s. The failing searches were slow, not the successful ones, so a per-level cap was the wrong kind of limit. A budget on total work would have kept them.

**Verdict:** the rotation cap stays, for bounded time, and its loss is known. `MAX_NP_TRIES` went with `mergeWindow`, the only thing it was capping.

## V6: propagation

**Tried to fix:**
- On the "no" side, only cuts could prove anything.
- On FHCP, cubic graphs: a path end has only 2 free edges, so P moves rarely line up.

**How:** before the tree, and again on every piece after a split, `propagate` repeats these rules until nothing changes:
- A vertex with 2 edges forces both.
- A vertex with 2 forced edges loses its other edges.
- The edge between the two ends of a chain of forced edges is deleted, because it would close a cycle short of every vertex.

A contradiction (a vertex left with fewer than 2 edges, or a short forced cycle) is a real "no".

**Result:**
- **v1Sparse:** 99.3% and 99.6%, and **272 of the 282 graphs without a cycle proved "no"** (up from 58).
- **FHCP:** 15, with the slowest run at 2.03 s. **402 of the 406 cubic graphs forced nothing at all:** with no degree-2 vertex, no rule ever fires. The other FHCP graphs forced about 0.8 edges per vertex, but deleted only 0.1–0.3% of their edges.

**Verdict:** kept. It's about 200 lines and cheap, and the "no" side went from almost nothing to almost everything on v1Sparse.

## V7: edge probes (dropped)

**Tried to fix:** cubic graphs, where forcing has nothing to start from.

**How:** for every edge that's still free:
- Delete it on a copy and propagate. A contradiction means every cycle needs it, so it's forced.
- Force it on a copy and propagate. A contradiction means no cycle can use it, so it's deleted.

This repeats in rounds until a round settles nothing. Propagation moved to a worklist so these copies were cheap.

**Result** (stopped at 880 of 1,001 FHCP graphs):
- **Found:** 17.
- **Cubic graphs:** about **1 probe hit per graph**. Deleting one edge does start forcing, but in a well-connected cubic graph that cascade almost never reaches a contradiction one level deep.
- **Other graphs:** they deleted about 4.5% of their edges, up from 0.1–0.3%.
- **Time:** 9.6 minutes for 880 graphs, against 0.64 minutes for V6 on all 1,001, and the slowest run took 14 s.

**Verdict:** dropped. It cost about 15 times the time for a few graphs, and it didn't do the one job it was added for. The worklist propagation stayed, as V6's implementation: it reaches the same fixed point, so V6's answers don't change.

## The rebase and V8

By V7, every weak spot had its own layer, and the algorithm was no longer the simple one we set out to build. So:

**Removed:**
- **V7:** `probe`, `clone`, `TestProbeCubic`, the `probes` and `probe_hits` stats, and the CLI's `shift7` entries.
- **`mergeWindow`:** together with `searchStretch`, `mergePath`, `longestPath`, `MAX_NP_TRIES` and `TestMergeWindow`.

**Changed:** V5 and V6 no longer have `mergeWindow`. Their NP part is now one `closeSeam` try on an open line. So their answers can differ slightly from the numbers above, which were measured with `mergeWindow` in place (that touches at most the few graphs that end with more than one line). The version numbers keep a gap: there is no `v7`.

**New, V8, the simplified version:** propagation → cuts and splits → Warnsdorff tree → free lines with the P stage, including the capped rotation close. **No exact search at all, so every step is polynomial.**
- A `true` always comes with a cycle.
- A "no" from forcing or cuts is a proof.
- Every other `false` is a miss, and the tables above say how often that happens.

### Results after the rebase

Measured on the same datasets, with V5, V6 and V8 in the same run. No false claims.

| | V5 | V6 | V8 |
| --- | --- | --- | --- |
| v1Sparse random | 98.3% | 99.3% | 99.1% |
| v1Sparse planted | 99.5% | 99.6% | 99.5% |
| v1Sparse "no" proved | 56 of 282 | 272 of 282 | 272 of 282 |
| v1Sparse median run | 53 µs | 9 µs | 8 µs |
| FHCP found | 12 | 15 | 15 |
| FHCP slowest run / total | 0.36 s / 0.36 min | 0.47 s / 0.44 min | 0.47 s / 0.44 min |

- **Dropping `mergeWindow` cost almost nothing:** V5 went from 99.6% to 99.5% on planted cycles, and nothing else moved.
- **`closeSeam`, the last exact search, buys 2 graphs:** V6 misses 9 v1Sparse cycles, and V8 misses 11. It finds nothing more on FHCP.
- **Propagation also makes things faster:** the median v1Sparse run drops from 53 µs (V5) to 9 µs (V6), because it settles most graphs without a cycle before any tree is built.

So V8, with no exact search at all, matches V6 within 2 graphs, and every step of it is polynomial.

## What we learned

- **Free lines were the core gain.** Letting both ends move and letting lines merge with each other did more than any window.
- **Propagation is what makes "no" possible.** Before it, the only proofs came from cuts.
- **Exact windows rarely paid for themselves.** Most misses were global (two ends far apart, or lines that need a long chain of changes), and a 12-vertex window can't see them.
- **FHCP is a wall for local reasoning.** It's mostly cubic, with no forced edges to start from and too few edges for merges to line up. Every local layer we added bought almost nothing there.
- **Measure what a layer buys before tuning it.** The caps showed that successful searches are fast and failing ones are slow, so a limit should cap total work, not breadth.

## What's next

So far the experiment reduced **how many** exact calls are needed. It has potential as a way of making the exponential part cheaper, but the other half is reducing **the time of each exact call**:

1. **Shrink the instance before the exact search.**
   - Propagation already finds chains of forced edges, and a forced chain a … b can be contracted to a single edge, so the exact solver sees fewer vertices.
   - The splits already turn one search of size n into searches of size n₁ + n₂, which is exponential in each piece instead of in the whole graph.
   - **Line division** goes further: with a complete line, {line[i], line[j]} cuts off the stretch between them when no edge leaves it.
2. **A cheaper exact search per call.** `hamiltonianPath` is plain backtracking, up to W! steps. A Held–Karp style search over subsets of the window costs about 2^W · W². For W = 12 that's roughly 590,000 steps instead of up to 4.8 × 10⁸.
3. **Use the P stage to guide an exact solver, not replace it.** Try the edges of the P stage's lines first when branching. An exact solver given that hint should find "yes" sooner, while still giving a real answer for "no".

Together that's an exact pipeline: propagation, splits and contraction shrink the graph, the P stage orders the search, and an exact solver decides what's left. The polynomial work then cuts the exponential time directly, instead of trying to avoid it.
