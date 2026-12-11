# Branching Solver: the experiments

A log of how [Branching Solver](BranchingSolver.md) was built, one step at a time: what each step added, why, what it measured, and what it cost. Unlike branchShift's experiments, every step here stayed; the plan was fixed in advance and the question was how much each part adds.

All results are from 2026-12-10, on three datasets:

- **default:** `benchmark/data/default.jsonl`, 3,000 graphs of 8–14 vertices, average degree 3.2; 2,816 have a cycle.
- **sparse:** `benchmark/data/sparse.jsonl`, 2,000 graphs of 15–26 vertices, average degree 2.65; 1,718 have a cycle.
- **FHCP ≤ 2000:** the 338 graphs of the FHCP challenge set with at most 2,000 vertices (`-max-vertices 2000`), all Hamiltonian, 30 s timeout.

Half of each seeded dataset is random graphs and half graphs with a planted cycle (`hamiltonian`). Brute force gives the ground truth. Percentages are "cycles found out of the graphs that have one". **No step ever claimed a cycle that doesn't exist**, and no step proved "no" on a graph with a cycle.

## Summary

| Step | Added | default random | default planted | sparse random | sparse planted | FHCP found | FHCP total |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pósa baseline | | 94.7% | 92.3% | 85.5% | 78.3% | 0* | |
| 2 | extend, rotate | 97.9% | 98.4% | 87.7% | 89.6% | 0* | 0.3 s* |
| 3 | take, give | 98.3% | 98.6% | 88.9% | 91.8% | 0 | 17.8 s |
| 3b | BFS starting line | 96.4% | 97.0% | 90.4% | 87.7% | 22 | 18.7 s |
| 4 | propagation, cut vertex, 2-cuts | 98.6% | 98.8% | 93.2% | 92.3% | 33 | 12.9 s |
| 5 | windows, exact searches | 100% | 100% | 100% | 99.7% | 40 | 55.9 s |
| 6 | split and stitch | 100% | 100% | 100% | 99.8% | 40 | 57.9 s |

\* Step 2's FHCP run was partial: 245 graphs for branching, 244 for Pósa, which timed out on many.

| Step | default median | sparse median | sparse slowest | no-cycle median (sparse) |
| --- | --- | --- | --- | --- |
| 2 | 3.2 µs | 5.3 µs | 0.16 ms | 6.6 µs |
| 3 | 3.9 µs | 5.9 µs | 0.19 ms | 11.4 µs |
| 3b | 5.8 µs | 9.0 µs | 0.13 ms | 15.4 µs |
| 4 | 7.0 µs | 6.9 µs | 0.48 ms | 5.7 µs |
| 5 | 8.1 µs | 13.2 µs | 10.0 ms | 10.4 µs |
| 6 | 7.4 µs | 11.3 µs | 11.4 ms | 9.3 µs |

Times are over the Hamiltonian random graphs unless the column says otherwise.

## Step 1: the state and the checks

**What:** `State`, `Bitset`, `Status`/`Outcome`, the dispatcher, and the test harness: `valid(State)` (now `share.Check`) after every stage, cycles checked edge by edge, the brute-force cross-check, and the known-graph table. Also a new minimal, immutable `bfs.BfsTree` (`lib/structures/bfs`), since the old one had been removed with branchPruner.

**Result:** nothing to measure. Every later step ran under these checks.

## Step 2: extend and rotate, plus the Pósa baseline

**What:** the smallest solver that can close a cycle. `extend` appends the longest stretch of a piece that touches an end of the line; `rotate` does a Pósa rotation when nothing extends. `posa` is the plain baseline: random start, random extension, random rotation, 10·n² steps.

**Result:** 97.9% / 87.7% on random graphs against Pósa's 94.7% / 85.5%, in about the same time. Choosing which end and which stretch beats choosing at random. Nothing on FHCP; Pósa spent 30 s on many FHCP graphs before giving up, while branching gave up in under a millisecond.

## Step 3: take and give

**What:** `take` inserts a stretch of a piece between two consecutive line vertices; `give` joins two pieces whose ends touch.

**First version was O(n²):** it scanned each piece to find a vertex's index. The fix was to make `Pos` hold the index in the piece too, read through `PieceOf`, and to find the best stretch per gap with one map of index ranges: O(m) per pass.

**Result:** +0.4 points on default, +1.2 on sparse. Still nothing on FHCP: the line starts from one vertex and the pieces are all single vertices, so take has little to work with.

## Step 3b: the BFS starting line

**What:** `bfsLine` builds the first line and pieces from a BFS tree from the highest-degree vertex: the line is the deepest branch through the root plus the second deepest, and every other branch is a piece along its deepest son. The idea came from branchPruner, but the tree is now built once and read through `bfsExtensions` (now `utilities/bfsChains.go`).

**Result:**

- **FHCP: 0 → 22 found.** Starting with long pieces is what makes take and give useful on big graphs.
- **sparse random:** 88.9% → 90.4%.
- **default:** 98.3% → 96.4% on random graphs; per graph, over both generators, 82 lost and 32 gained.
- **planted graphs dropped** on both datasets (sparse 91.8% → 87.7%). Steps 2–3 were probably helped by the planted cycle's labels (`0 → 1 → …`, and ties go to the lowest label); the BFS order removes that luck.

Kept for the FHCP gain; the losses on small dense graphs were expected to come back with windows, and they did.

## Step 4: reductions

**What:** a reduction phase that runs to a fixpoint before anything is built:

- `propagate`: forced edges, removed edges, and contradictions.
- `cutVertex`: disconnected or a cut vertex proves "no".
- `twoCut`: type-1 separation pairs; 3+ sides proves "no", 2 sides removes the edge between the cut vertices.

**Bug found while tracing a test by hand:** on a forced path of two vertices, the "short closing edge" is the forced edge itself, and the first version deleted it.

**Result:**

- **default random:** 96.4% → 98.6%; **sparse random:** 90.4% → 93.2%. Per graph, over both generators: 65 gained and 9 lost on default, 112 gained and 46 lost on sparse.
- **Graphs without a cycle finish 2–3× faster:** sparse median 15.4 → 5.7 µs. Most are now proved "no" before any line exists.
- **FHCP: 22 → 33 found, none lost, and the slowest run fell from 3.2 s to 0.32 s.** Removed edges leave take and give less to scan.
- Fixed cost on Hamiltonian graphs: default median 5.8 → 7.0 µs.

## Step 5: windows and exact searches

**What:**

- `window`: for each piece, a window of ≤ 20 vertices (the piece, the line stretch around it, other pieces touching it) searched exactly for a path that keeps the stretch's inner ends.
- `closeWindow`: a complete line that doesn't close gets its first and last stretches searched for a closing path; ≤ 20 vertices are searched whole.
- Backtracking up to 12 vertices, Held–Karp up to 20, pieces kept whole first.

**Result:**

- **default: 100%. sparse random: 100%; planted: 99.7% (3 misses).** On graphs this size a complete line gets an exact cycle search, so the solver is nearly exact.
- **FHCP: 33 → 40 found, none lost.**
- **Cost:** sparse p90 went from 36 µs to 2.0 ms and the slowest run to 12.5 ms; FHCP total time 12.9 s → 55.9 s, median 16 → 68 ms. Each 20-vertex Held–Karp allocates 4 MB and walks 2^20 subsets, and `window` retries every piece whenever rotations run out.

The 3 misses (sparse 279, 547, 1574) gave up after 1–12 ms rather than timing out: the window stage found no piece it could place.

## Step 6: split and stitch

**What:** after the reductions, the most balanced type-1 2-vertex cut with ≥ 2 vertices per side splits the graph into two children (side + `a` + `b` + a dummy joined to both), each solved by the whole pipeline; their `a → b` paths are stitched into the cycle.

**Result:**

- **sparse planted: 1,715 → 1,716** (graph 1574, now found in 0.9 ms). 279 and 547 are still missed.
- **No other answer changed,** on any dataset. The seeded graphs rarely have a balanced 2-cut.
- **FHCP: 40 found, the same 40.** The split does fire: 27 graphs got 1.5× faster or more (337, 280 and 256 by 4–5×) and 23 got 1.5× slower or more (258, 173, 330 by about 3.5×). Total 55.9 → 57.9 s.

**Why splits can cost more:** both children are solved even when the first fails, and on gadget-built graphs the most balanced cut can still leave a tiny side, so the big child is nearly the whole graph.

### The whole FHCP set

Step 6 on all 1,001 FHCP graphs: **51 found**, 10 timeouts (all over 5,000 vertices), 1,346 s in all, median 0.55 s. The hit rate falls with size: 26 of 171 up to 1,000 vertices, 1 of 174 above 5,000. Every hit is a dense graph (11 of 11) or a graph with degrees 3 and 4 (40 of 314); the cubic graphs (0 of 88) and those with degree-2 vertices around hubs (0 of 588) get nothing. Details in [The whole FHCP set](BranchingSolver.md#the-whole-fhcp-set).

## Step 7: cheaper windows, reach, early split stop

**What:**

- **Failed windows are remembered** (`State.FailedWindows`). `window` runs once per line length, but on a long line every piece before the one that fits is searched again on each call, with the same vertices: the build never changes `Adj`, so a failed search is skipped exactly.
- **Fail fast:** the degree check backtracking does at each step now runs once before Held–Karp too.
- **The Held–Karp table is reused** (`sync.Pool`) instead of 4 MB per search.
- **Small windows first:** each piece gets a 12-vertex window (backtracking) before the 20-vertex one.
- **`windowReach`:** a new stage after `window`, whose windows also take in pieces touching pieces already in them. Targets sparse 279 and 547.
- **Splits stop early:** the smaller child goes first; if it isn't found, the bigger child only gets its reductions and the graph falls back to its own build.

**Result** (`runs/*-2026-12-10_142340.csv` against `step6-*.csv`):

- **No answer changed** on any dataset: 2,816 / 1,716 / 40 found, the same graphs.
- **FHCP ≤ 2000: total 57.9 → 20.4 s, median 68 → 26 ms, slowest 1.8 → 0.69 s.**
- **sparse:** median 12.0 → 7.3 µs, p90 1.9 → 0.9 ms, total 1.09 → 0.48 s. **default:** about the same (median 6.4 → 6.8 µs).
- **sparse 279 and 547 are still missed,** but give up in 0.5 and 0.7 ms instead of 2.2 and 9.4: `windowReach` doesn't place what they need.

The time came back without a single answer lost; the found count on FHCP didn't move, so cubic and hub graphs are still the wall.

## Step 8: backtracking

**What:** `backtrack`, a last build stage that searches exactly when every heuristic is stuck: branch on one edge (used / not used), run `propagate` and `cutVertex` after each choice, undo a refuted branch through an edge trail on the State. The line's edges are tried first. It runs until the timeout; a search that ends proves "no".

**Why:** every other stage is local, and FHCP graphs are built so that one choice decides things far away. Forcing after each choice is what an exact search can use on them, mostly on cubic and degree-3/4 graphs.

**Result** (seeded sets, and the first 143 FHCP ≤ 2000 graphs of a run that was still going):

- **sparse: 1,716 → 1,718,** every Hamiltonian graph of both seeded sets found (279 and 547 now close in about 1 ms). No false claims, no losses.
- **FHCP: 56 found on the first 143 graphs, against 18 for step 7 on the same graphs,** none lost: cubic 0 → 4, degrees 3–4 13 → 33, hubs 0 → 14. 53 of the 56 took under 1 s; none took 1–10 s; 3 took over 10 s.
- **Cost:** the other 87 used the whole 30 s, so the FHCP run went from 20 s to hours.

**Reverted** to measure, on its own, how much plain retries of the heuristics give (step 9). The code is kept out of the tree; this entry is the record of the design.

## Step 9: restarts

**What:** no backtracking. When the build gets stuck, `solve` starts it over from a random root, up to 100 times (`Config.Restarts`), keeping the reduced graph and the failed-window memo.

**Why:** step 7 gave up in a median of 26 ms out of 30 s, and the every-root tests show that the root decides much of what closes. This measures how far retries alone go, against step 8's backtracking.

**Result** (`runs/*-2026-12-10_191619.csv` against step 7's `*-2026-12-10_142340.csv`):

| FHCP ≤ 2000 | Graphs | Step 7 | Step 9 |
| --- | --- | --- | --- |
| Cubic | 53 | 0 | **34** |
| Degrees 3–4 | 181 | 29 | **94** |
| Dense | 11 | 11 | 11 |
| Hubs and other | 93 | 0 | 0 |
| **All** | **338** | **40** | **139** |

- **FHCP ≤ 2000: 40 → 139 found, none lost.** By size: 44 / 42 / 27 / 26 found for ≤ 500, 501–1,000, 1,001–1,500 and 1,501–2,000 vertices.
- **Cost:** 20.6 min for the whole run (step 7: 20 s; step 8's backtracking took hours for less than half the set). A found graph takes a median of 151 ms, p90 1.6 s, slowest 23 s. 5 timeouts, all hub graphs of 1,500+ vertices where one try takes ~0.3 s.
- **Seeded sets: every Hamiltonian graph found** (sparse 1,716 → 1,718: restarts close 279 and 547 too), no false claims. Medians about the same (default 6.8 → 7.1 µs); the slowest sparse run went from 9 to 164 ms, a graph without a cycle that no reduction proves, retried 100 times.
- **Against backtracking** (step 8, on the 115 graphs both runs reached): restarts found 53 and backtracking 48, but different ones. Restarts win on cubic (12 against 4) and degree 3–4 (36 against 27); backtracking found 12 hub graphs, restarts none. Together: 70.

## Step 10: restarts, then backtracking

**What:** step 9's restarts unchanged, then step 8's backtracking (`Config.Backtrack`) on the time left, guided by the last line. Every step 9 find comes before the search, so none can be lost unless the 100 tries themselves time out.

**Why:** restarts win on cubic and degree-3/4 graphs, backtracking is the only thing that found hub graphs (12 of 26 on step 8's sample, restarts 0).

**Result** (the first 21 FHCP ≤ 2000 graphs of a run that was stopped): 4 graphs step 9 missed were found (graph1, 104, 109, 110), each by a search of about 0.1 s; graph101 used the whole 30 s, as in step 8.

**Reverted:** the search is exact only given unbounded time, and its cost is exponential in the worst case; only the timeout bounds it, so every graph both methods miss takes the whole 30 s. Step 9 is the final version.

## Step 11: best-ranked roots

**What:** the restarts try roots best-first instead of at random, and never the same root twice. A root's score is the starting line `bfsLine` would build from it: fewest pieces first, then the longest line. The first try still uses the highest-degree root.

**Why:** in step 9 (time ÷ step 7's time ≈ tries), the 99 graphs that needed restarts took a median of ~20 tries and 30 of them more than 50: a root that works is rare. Picking a single best root would need a score that predicts success almost perfectly; ranking all of them only needs it to help a little, and costs nothing when it doesn't. Random draws also repeated roots: on graphs of ≤ 26 vertices most of the 100 tries rebuilt a line that had already failed.

**Result** (the first 171 FHCP ≤ 2000 graphs): **worse.** 65 found against step 9's 74 on the same graphs: 11 degree 3–4 graphs lost, 2 cubic ones gained. Finds took a median of ~31 tries' worth of time against ~20, and the run was 20% slower.

**Why:** the score doesn't pick good roots, it picks similar ones. Neighbouring vertices build nearly the same BFS tree and get nearly the same score, so the top roots sit in one region and the tries are variations of one starting line. Random roots spread over the graph, and that spread is what restarts need. **Reverted** for step 12.

## Step 12: farthest-first roots

**What:** each restart starts from the vertex farthest, by BFS distance, from every root tried so far (farthest-first traversal, Gonzalez 1985), the lowest label on a tie. The first try keeps the highest-degree root.

**Why:** deterministic by a rule rather than by a seeded generator, and spread over the graph by construction, the property step 11 lost. Never repeats a root, and stops once every vertex has been one.

**Result:** pending.

## What's next

See [What can be improved](BranchingSolver.md#what-can-be-improved). In short: make the windows cheaper (reuse the table, small windows first, skip windows that already failed), let windows reach pieces through other pieces, stop a split when its smaller child fails, then add the stats entry, ablation and cutoffs. Cubic graphs remain the wall.
