# Branching Solver

The final Hamiltonian cycle solver of the project: one clean rewrite of the ideas that worked in [branch & prune](../BranchPruner/BranchPruneIdea.md) (BFS tree, take, give) and [branch shift](../BranchShift/BranchShift.md) (rotations, windows, cuts, propagation), built so that every idea is a small stage of its own. It's inexact: it never claims a cycle that isn't there, it proves "no" only with a real proof, and otherwise it says "not found". Each step, what it tried to fix and what it measured: [BranchingSolverExperiments.md](BranchingSolverExperiments.md). Every algorithm and heuristic it uses, under its standard name, with what measuring it showed: [BranchingSolverTechniques.md](BranchingSolverTechniques.md).

Each technique is also a solver of its own (`reductions`, `pathCover`, `windows`, and the `posa` baseline), so what each one adds can be measured alone; the branching solver is their composition (see [Files](#files) and [Each technique alone](#each-technique-alone)).

## Why a rewrite

Both earlier solvers grew by adding layers to a tree structure, and both paid for it:

- **Maintained fields.** branchPruner's `BfsTree` and branchShift's `DfsTree` carried depths, labels, branch ids and lowpoints that every move had to keep in step, or that went stale. Most of the cost and most of the bugs were there.
- **Layers on layers.** Each fix for the FHCP graphs added one more mechanism, until it was hard to tell which ones still paid for themselves.

branchingSolver keeps the ideas and drops the bookkeeping:

- **One `State`,** and nothing in it that has to be repaired after a move. Anything derivable (depth, lowpoints, forced paths, the BFS tree) is computed when a stage needs it and dropped afterwards.
- **Every idea is a stage:** `func(s *State) (progress bool)`, one file of 50–100 lines. Stages talk only through the `State`, and each technique is also a solver of its own, so what it adds can be measured alone.
- **A plain Pósa solver** over the same `State` (`posa/`, its own solver) is kept as the baseline.

## The answer

| Status | Meaning |
| --- | --- |
| `Found` | `Cycle` holds a Hamiltonian cycle; the tests check it edge by edge |
| `ProvenNone` | A real proof: a forcing contradiction |
| `NotFound` | Neither: the stages ran out of moves |

Through the dispatcher (`solvers.SolverFunc`) the answer is a `bool`, `true` only for `Found`. A caller that wants the status or the cycle passes an optional `*pathcover.Outcome` after the graph, as AGENTS.md describes. A vertex of degree ≤ 1 is an error, the early stop every Hamiltonian solver shares.

## The state

`pathCover/core/state.go`. Adjacency is a bitset per vertex (`pathCover/core/bitset.go`): O(1) edge tests, n²/8 bytes in all.

| Field | What it holds |
| --- | --- |
| `Adj` | The edges still usable. Reductions remove edges; nothing adds them |
| `Forced` | Edges every Hamiltonian cycle must use, a subset of `Adj` |
| `Line` | The path being grown into the cycle |
| `Pieces` | Paths off the line; a lone vertex is a piece of length 1. Line and pieces together cover every vertex |
| `PieceOf`, `Pos` | For each vertex: which piece it's in (`NoIndex` when on the line), and its index on the line or in its piece. Both lookups are O(1) |
| `Root` | Where the line is built from: the vertex of highest degree, then a new one drawn from `Rand` on every restart |
| `Status`, `Cycle` | The answer once a stage settles it |
| `RotatedEnds`, `RotatedAt` | The ends rotations have produced since the line last changed length |
| `FailedWindows` | Window searches that found no path. The edges don't change during a build, so they are never run again |
| `Rand` | The only source of randomness, so a seed fixes the run: the restarts draw their roots from it, and the Pósa baseline its moves |

`PieceOf` and `Pos` are the only index fields, and every line/piece helper in `pathCover/core/line.go` rewrites them as it moves vertices. That was the price of making take O(m) instead of O(n²).

## The pipeline

```
NewState (every vertex its own piece)
degree ≤ 1 → error
solve:
    reduce, to a fixpoint:  propagate
    settled → done
    build, until settled or a pass makes no progress:
        bfsLine → extend → take → closeWindow → rotate → window
        stuck → start over from a root drawn from the seeded generator, up to `restarts` times (default RESTARTS = 100, `-restarts` in the CLI)
```

### Versions

| Version | CLI name | What |
| --- | --- | --- |
| `v1` (default) | `branching` | The pipeline above, as plain calls: `solve` (reduce, build) and `build`, each phase a loop over one `\|\|` chain |
| `debug_v1` | `branching-debug` | v1 that prints its stats (see [Stats](#stats-what-each-part-did)) |
| `dfs` | `branching-dfs` | v1 with each try's first line and pieces from a DFS tree (`pathcover.DfsLine`) instead of a BFS tree; same longest-path line and deepest-son chains, so only the tree differs |
| `notree` | `branching-notree` | v1 with no starting tree: every vertex starts as its own piece and `extend` starts the line at the root |

Earlier versions were removed to keep one copy of the pipeline: a `Config` version with stage lists for ablation (the plain-call version gave the same answers graph by graph, FHCP ≤ 2000: 126 and 126, 0 differences, and is now `v1`) and `v2`, hubs last (see [Hubs last](#hubs-last-removed)).

In both phases a pass runs the stages in order and **starts again from the first one after any progress**, so the cheap stages always run before the expensive ones. The phases are separate because reductions only remove edges and build stages only move vertices: nothing the build does can enable a new reduction, so the cut checks run once instead of on every pass.

### Restarts

The starting line decides most of what the build stages can do, and it comes from one root. When the build gets stuck, `build` clears the line and the pieces (`State.Restart`) and builds again from another root, up to `restarts` times: an argument of every version (`RESTARTS` = 100 when it is left out, `-restarts` in the CLI), so it is tuned per run instead of per version. On FHCP ≤ 2000, 1,000 restarts instead of 100 lost no graph and found 18 more (median 1.2 s each), but the graphs it misses run to the timeout instead of stopping at about 2 s.

- **Which roots** (`State.Restart`, `pathCover/core/state.go`): the first try keeps the highest-degree root; each restart draws its root from `s.Rand`, seeded with 0, so a run is reproducible. Roots may repeat on small graphs. Farthest-first roots (`FarthestRoot`, Gonzalez 1985: each restart from the vertex farthest from every root tried so far) were tried as a deterministic alternative in step 12 and found fewer graphs (126 vs 139 on FHCP ≤ 2000, mostly cubic), and were removed.
- **What carries over:** the reduced graph and `FailedWindows`; the build never changes `Adj`, so a window that failed once fails again.

### Reductions (`reductions/core/`)

- **`propagate`** (`propagate.go`, `forcing.go`): the rules every Hamiltonian cycle obeys, applied with a work queue until nothing changes:
  - a vertex with 2 edges uses both, so they're forced;
  - a vertex with 2 forced edges uses no other, so the rest are removed;
  - the edge joining the two ends of a forced path that misses a vertex would close a short cycle, so it's removed.

  A vertex left with < 2 edges, one with 3 forced edges, or a short forced cycle proves "no". Forced edges through every vertex are the cycle. The paths' ends and sizes live in a scratch struct rebuilt on every call.

### Removed after the stats: cut checks, split and stitch

`cutVertex` (a disconnected graph or a cut vertex proves "no"), `twoCut` (a 2-vertex cut with 3+ sides proves "no"; with 2 sides the edge between the cut vertices is removed) and the split below all read one Hopcroft–Tarjan DFS (`lowpoints.go`). The `branching-debug` stats on default, sparse and FHCP ≤ 2000 showed every one of the 450 "no" proofs came from `propagate`: `cutVertex` never fired, `twoCut` removed one edge on one graph that was found anyway, and the split proved nothing. The split did close 411 small seeded graphs first, so it was removed and the run repeated to see whether the build finds them on its own. The split worked like this:

- **Each side becomes a child `State`:** the side, `a`, `b`, and a dummy vertex joined only to `a` and `b`. The dummy has degree 2, so a child cycle must use `a–dummy–b`, and what's left is an `a → b` path through the side. The graph has a cycle exactly when both children do.
- **Each child runs the whole pipeline** (`solve`), so it can split again. The smaller child goes first.
- **Early stop:** if the smaller child is not found, the graph can't be found through the split. The bigger child then only runs its reductions (a proof there still proves "no"), and the graph goes on to its own build, so a failed split costs about as much as not splitting.
- **Stitch:** drop the dummies; the two `a → b` paths, one reversed, make the cycle. A child proven "no" proves the graph "no".

### Build (`pathCover/core/`, `windows/core/`)

- **`bfsLine`** (`pathCover/core/bfsLine.go`, `bfsChains.go`): only on an empty line. A BFS tree from the root; the line is the deepest branch through the root and the second deepest, and every other branch becomes a piece along its deepest son. `bfs.BfsTree` is minimal and immutable; the derivations (heights, chains) are functions in `pathCover/core`.
- **`extend`** (`extend.go`): append the longest stretch of a piece that touches the tail (or the head), cut to its farther end.
- **`take`** (`take.go`): insert a stretch of a piece between two consecutive line vertices whose off-line neighbours are in that piece. Per gap it records the lowest and highest index each piece reaches next to `L[i+1]`, so the best stretch is found in O(m) per pass.
- **`give`** (removed): joined two pieces whose ends touch. Without it, FHCP ≤ 2000 found 141 graphs instead of 135 (17 gained, 11 lost, all small and quick either way) in 22.5 min instead of 28.7, and default and sparse were unchanged: `give` steered each try to a worse line than leaving the pieces for `extend` and `take`. See [variants](../../../backend/lib/solvers/hamiltonian/branchingSolver/variants/README.md).
- **`closeWindow`** (`closeWindow.go`): for a line with every vertex whose ends don't touch. The window is its first and last stretches (≤ 20 vertices together); an exact search looks for a path through them that starts next to the middle stretch's tail and ends next to its head. A line of ≤ 20 vertices is searched whole, as a cycle.
- **`rotate`** (`rotate.go`): a Pósa rotation at either end, preferring new ends with an off-line neighbour (or, on a complete line, one touching the other end). It never returns to an end already seen at the current line length.
- **`window`** (`window.go`): for each piece, a window: the piece, the line stretch around where it attaches, and other pieces touching that stretch. An exact search finds a path through all of it that keeps the stretch's inner ends and the pieces whole; the path replaces the stretch (`SpliceLine`), so the line grows by every piece in the window. Each piece gets one window of ≤ 20 vertices. Removed after the variant runs, with no graph lost or gained anywhere and the same time: a ≤ 12-vertex window tried first, and a second search that let the window break pieces apart.
- **`windowReach`** (removed): windows that also took in pieces touching the pieces already in them. On FHCP ≤ 2000 (stats run) it placed pieces 53 times on 23 graphs, none of them found, and it never moved on a found graph, so it was dropped.

### Hubs last (removed)

Step 13, branching `v2`, since removed: it changed no answer, so it only added code. A hub is a vertex whose degree is at least 3× the median degree; a Hamiltonian cycle uses only 2 of its edges, so most of them mislead the build. With hubs last, each try:

1. hides every unforced edge at a hub, and moves a hub root to the highest-degree vertex that isn't one;
2. builds on what is left, where the hubs are lone pieces;
3. restores the edges and builds on, so `take` and `give` (since removed) could use a hub to join two pieces or slip between two line vertices.

A graph without hubs (cubic, degree 3–4, dense) builds exactly as in v1. On FHCP ≤ 2000 it changed no answer: no graph gained or lost, and the hub graphs stopped timing out (5 → 0, 10.2 → 6.0 min). Why it can't do more: [Misses](#misses).

### Exact searches

`windows/core/`: `windowGraph.go`, `pathDfs.go`, `heldKarp.go`. The window becomes a small graph with one `uint32` neighbour mask per vertex.

- **Pieces as forced chains first:** an inner piece vertex may only step to its two piece neighbours, which keeps pieces whole and prunes most paths. If that finds nothing, the search is retried with pieces free.
- **Before searching:** a window where some vertex already has too few window edges (2, or 1 for a possible end) is turned down, and a window that already failed (same vertices, ends and inner piece vertices) is not searched again (`State.FailedWindows`).
- **≤ 12 vertices:** backtracking that cuts a branch as soon as an unvisited vertex has too few ways in and out left.
- **13–20 vertices:** Held–Karp. `reach[mask]` is the mask of vertices a path from vertex 0 over exactly `mask` can end at, one word per subset; the path is rebuilt by walking the table back. The 4 MB tables are reused through a `sync.Pool`.

### Why it always stops

- Reductions only remove edges.
- Every successful build stage but rotate makes the line longer, and the line never gets shorter. Rotate never revisits an end at the same line length, so it runs out.
- The build starts over at most `restarts` times.
- Every long loop checks `ctx` every 2^16 steps (`State.Tick`).

## Files

Every technique is its own solver under `lib/solvers/hamiltonian/`, built like `posa`: the algorithm in `<name>/core/`, and the root holding only the dispatcher and its versions. The branching solver is the composition: `branchingSolver/v1.go` imports reductions, pathCover and windows and calls their stages by name, so each call says which package it comes from (`reductions.Reduce`, `pathcover.Rotate`, `windows.Window`). Start reading at `branchingSolver/v1.go`: `SolverV1` and `solve` are the whole pipeline, top to bottom (reduce, build).

| Where | File | What |
| --- | --- | --- |
| `pathCover/core/` | `state.go`, `bitset.go`, `line.go` | The path cover every solver works on (line and pieces), its bitsets, and the line and piece helpers; `CheckDegrees`, `CloseIfDone`, `Restart`, `Outcome` |
| | `stats.go` | `Stats`, `Moved` and `Count`: what a run did, counted into the State |
| | `result.go` | `Status`, `Outcome`, and `WithOutcome`, the dispatcher adapter every solver uses |
| | `check.go` | `Check`: the State invariants the tests verify after a stage or a whole run |
| | `bfsLine.go`, `bfsChains.go` | The starting line and pieces from a BFS tree, and `DfsLine`, the same from a DFS tree |
| | `extend.go`, `take.go`, `rotate.go` | The deterministic moves, one function each |
| | `solver.go` | `Solve`: the moves as one `\|\|` loop, plus restarts (`-solvers pathcover` = v1, no restarts; `pathcover-restarts` = v2, `-restarts` restarts) |
| | `testgraphs/` | Graphs, State builders and checks the tests of every package share |
| `posa/core/` | `posa.go` | Pósa's random `Extend` and `Rotate` on a single path, and the baseline's `Solve` (`-solvers posa`), at most 10·n² steps |
| `reductions/core/` | `propagate.go`, `forcing.go` | Forced-edge propagation: the rules, and their scratch bookkeeping |
| | `solver.go` | `Reduce` (propagation to its fixpoint) and `Solve`: the reductions alone (`-solvers reductions`) |
| `windows/core/` | `window.go`, `closeWindow.go` | The window stages |
| | `windowGraph.go`, `pathDfs.go`, `heldKarp.go` | The window graph and its exact searches |
| | `solver.go` | `Solve`: the BFS line repaired by windows alone (`-solvers windows`) |
| `branchingSolver/` | `v1.go` | `SolverV1`, `solve` and `build`: the reductions, then the path-cover moves and the windows interleaved, with restarts |
| | `debug.go` | `DebugV1` (`debug_v1`, `-solvers branching-debug`): v1 that prints its stats with `BRANCHING_STATS`; `SolverDfs` and `SolverNoTree`, the starting-line comparisons |
| | `dispatcher.go` | `GetSolver`: `v1` (the default), `debug_v1`, `dfs` and `notree` |

## Tests

Next to the code they test, in each package; run them all with `tools/testBranching.sh` (`--full` for the long ones):

- **`pathcover.Check`** after each stage in the stage tests, and at the end of every branching and reductions run: line and pieces are paths in `Adj`, cover every vertex once, and the index fields match.
- **Known graphs:** K4, K6, C5, C8, house, Petersen, two triangles, graphs with a 2-vertex cut; each across matrix, list and bitmap.
- **Against brute force** (n ≤ 12, several densities, random and planted, random root): no false cycle, no false "no".
- **Reductions:** the graph left by the reductions has a cycle exactly when the original does (brute force on both).
- **Windows:** backtracking and Held–Karp agree on 440 random windows, and every path is checked.
- **Every root:** every known Hamiltonian graph closes from every root.
- **Each technique's solver** (`reductions`, `pathCover`, `windows`, `posa`) has the same set of its own: known graphs, brute force, degree ≤ 1, dispatcher and cancellation.

## How to benchmark it

From `backend/`:

```bash
make build cmd
# Seeded datasets, with brute force for the ground truth
./bin/cmd -graphs 0 -graph-output benchmark/data/default.jsonl -csv-output benchmark/runs/default.csv -solvers brute,branching -timeout-on 10s
./bin/cmd -graphs 0 -graph-output benchmark/data/sparse.jsonl  -csv-output benchmark/runs/sparse.csv  -solvers brute,branching -timeout-on 10s
# FHCP (tools/downloadFhcp.sh), graphs of at most 2000 vertices
./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -max-vertices 2000 -csv-output benchmark/runs/fhcp2000.csv -solvers branching -timeout-on 30s
# Each technique alone, next to the whole solver
./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -max-vertices 1000 -csv-output benchmark/runs/fhcp1000-algos.csv \
  -solvers posa,reductions,pathcover,pathcover-restarts,windows,branching -timeout-on 30s
```

### Stats: what each part did

`-solvers branching-debug` (version `debug_v1`, `branchingSolver/debug.go`) runs the same code as `branching`, with the same answers. With `BRANCHING_STATS` set it prints one JSON line per graph to stderr:

```bash
BRANCHING_STATS=1 ./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -max-vertices 2000 \
  -csv-output benchmark/runs/fhcp2000-debug.csv -solvers branching-debug -timeout-on 30s \
  2>&1 >/dev/null | grep '^{' > benchmark/runs/fhcp2000-stats.jsonl
```

| Key | Meaning |
| --- | --- |
| `vertices`, `edges` | The graph's size |
| `status` | `found`, `provenNone` or `notFound` |
| `error` | Set on a timeout or a rejected graph (degree ≤ 1); such a graph has no CSV row |
| `closed_by` | When found: the stage whose progress closed the cycle, or `propagate` when the forced edges formed it |
| `best_line` | The most vertices the line held at once, over every try. Equal to `vertices` on a miss means some line covered the graph and only the closing failed |
| `moves` | How many times each stage made progress: `propagate`, `bfsLine`, `extend`, `take`, `give`, `closeWindow`, `rotate`, `window`; `dfsLine` for `branching-dfs` |
| | And events: `restart`; `memoSkip` (a window search skipped because it failed before); `dfsFound` / `hkFound` (which exact search found a path) |

On a timeout the line still holds the counts up to that point. The lines carry no graph id: lines without `error` match the CSV rows in order (`row_number() over ()` on both, with `set threads=1` in duckdb).

The counters are always on (one map increment per successful stage or search), so `branching` pays for them too; only `branching-debug` prints them.

## Results

Step 9 (the final version: the full pipeline with restarts), 2026-12-10, analyzed with duckdb.

- **default:** 3,000 graphs of 8–14 vertices, average degree 3.2; 2,816 have a cycle.
- **sparse:** 2,000 graphs of 15–26 vertices, average degree 2.65; 1,718 have a cycle.
- **FHCP ≤ 2000:** the 338 graphs of the FHCP challenge set with at most 2,000 vertices, all Hamiltonian.

Half of each seeded dataset is random graphs and half graphs with a planted cycle. Brute force gives the ground truth.

| Dataset | Found | Median | Slowest | Brute force median |
| --- | --- | --- | --- | --- |
| default, random | **100%** of 1,295 | 7.6 µs | 1.8 ms | 0.4 µs |
| default, planted | **100%** of 1,521 | 7.6 µs | 2.2 ms | 0.3 µs |
| sparse, random | **100%** of 691 | 8.1 µs | 3.8 ms | 1.7 µs |
| sparse, planted | **100%** of 1,027 | 9.6 µs | 4.4 ms | 0.9 µs |
| FHCP ≤ 2000 | **139 of 338** | 151 ms | 23 s | |

No run on any dataset claimed a cycle that isn't there. Graphs without a cycle finish in a median of 2.9 µs (default) and 6.8 µs (sparse), most of them settled by the reductions; the CSV doesn't tell a proof from a miss.

For comparison, the Pósa baseline on the same seeded graphs finds 94.7% / 92.3% (default, random / planted) and 85.5% / 78.3% (sparse), and found nothing in a partial FHCP run (244 graphs, many timing out at 30 s).

### FHCP ≤ 2000

The whole run takes 20.6 min at a 30 s timeout; 5 graphs time out.

| Kind | Graphs | Step 6 | Step 9 |
| --- | --- | --- | --- |
| Dense (average degree > 10) | 11 | 11 | 11 |
| Degrees 3 and 4 | 181 | 29 | **94** |
| Cubic | 53 | 0 | **34** |
| Min degree 2 with hubs, or min degree 4 | 93 | 0 | 0 |

| Vertices | Graphs | Step 6 | Step 9 |
| --- | --- | --- | --- |
| ≤ 500 | 84 | 13 | 44 |
| 501–1,000 | 87 | 13 | 42 |
| 1,001–1,500 | 68 | 7 | 27 |
| 1,501–2,000 | 99 | 7 | 26 |

The kinds come from `tools/fhcpMeta.sh`, which writes each graph's size and min/max degree to `benchmark/data/fhcp-meta.csv` for joining with a run. For reference, branchShift's docs report 15 of 1,001 for its V6 and V8.

### Each technique alone

FHCP ≤ 1000 (171 graphs), each technique's solver against the whole branching solver, 30 s timeout (`runs/fhcp1000-algos.csv`; run with step 12's farthest-first roots, which find the same 80 as step 9 on these graphs).

| Solver | What it runs | Found | Timeouts | Total time |
| --- | --- | --- | --- | --- |
| `branching` | Everything | **80** | 0 | 127 s |
| `pathcover-restarts` | BFS line + extend, take, give (since removed), rotate, 100 restarts | 66 | 5 | 173 s |
| `pathcover` | The same, one root | 14 | 0 | 5 s |
| `reductions` | Propagation, cut proofs, splits (at the time; now propagation alone) | 10 | 0 | 0.2 s |
| `posa` | Pósa's random rotation–extension, 10·n² steps | 1 | 0 | 152 s |
| `windows` | BFS line + window searches only | 0 | 0 | 14 s |

- **Restarts carry the build:** one root finds 14, restarts 66, and every cubic graph found depends on them (0 → 25).
- **Reductions settle the dense graphs** on their own, in under a millisecond, and keep path cover from timing out on graphs the reductions shrink.
- **Windows find nothing alone, but add 9 graphs** path cover with restarts can't reach, and save time on the hard ones by closing tries earlier.
- **Pósa's random algorithm alone** finds 1, which branching also finds.

### The whole FHCP set

Step 12 (farthest-first roots), all 1,001 graphs (66 to 9,528 vertices) at 30 s, 4 h 44 min (`runs/fhcpfull-step12.csv`): **179 found** (step 6: 51, none of them lost), 389 timeouts. Step 9 on the whole set is pending.

| Vertices | Graphs | Found | Timeouts |
| --- | --- | --- | --- |
| ≤ 2,000 | 338 | 126 | 4 |
| 2,001–5,000 | 489 | 51 | 230 |
| > 5,000 | 174 | 2 | 155 |

| Kind | Graphs | Found | Timeouts |
| --- | --- | --- | --- |
| Cubic | 102 | 35 | 27 |
| Max degree 4 | 321 | 133 | 57 |
| Max degree 5–8 | 38 | 0 | 13 |
| Dense (average degree > 20) | 11 | 11 | 0 |
| Sparse hubs | 529 | 0 | 292 |

Above 2,000 vertices the 30 s limit binds more than the method: most of those runs time out partway through their 101 tries.

### Hits

- **Small and medium random graphs:** every Hamiltonian graph of both seeded sets. With ≤ 20 vertices, a complete line gets an exact cycle search (`closeWindow`), and restarts take care of the few lines that start badly.
- **Proofs.** Forcing settles most graphs without a cycle in a few microseconds.
- **FHCP, dense graphs:** all 11 (near-complete, average degree 200–560, with a few degree-2 vertices).
- **FHCP, cubic and degree 3–4 graphs:** 128 of 234. The starting line, which comes from one root, decides most of what the stages can do; restarts from other roots are what made these work.

### Misses

- **FHCP, sparse hub graphs:** none of the 529 (53% of the set). Most are a 3-regular mesh where every vertex also has one edge to a hub, with anywhere from 2 to over 100 hubs. A cycle passes each hub once, so with k hubs the mesh must be covered by exactly k paths, each running from one hub to the next: the cubic problem again, with the extra demand that every path ends at the right hubs. Re-rooting doesn't help, and neither did building without the hubs first (step 13, since removed). 421 of them have more than 20 hubs, too many to glue k paths exactly. A backtracking search on forced edges found 12 of 26 hub graphs in an experiment (steps 8 and 10), but its cost is exponential and only the timeout bounds it, so it was left out.
- **FHCP, cubic and degree 3–4:** 106 of 234 missed. The windows (20 vertices) are local and the line's mistakes are global.
- **Speed against brute force:** on these small graphs brute force is 10–25× faster at the median. The solver pays off where brute force blows up.

### Costs

- **Restarts on graphs it can't close:** up to 101 builds. On the seeded sets that's at most a few ms (the slowest sparse run, a graph with no cycle that no reduction proves, took 164 ms); on FHCP the misses take a median of about 2 s, and graphs of 1,500+ vertices where one try costs ~0.3 s hit the timeout.
- **Windows:** a failed window search is remembered and never repeated, the Held–Karp tables are reused, and small windows went first (since removed: one 20-vertex window costs the same now that failures are remembered); together they cut FHCP ≤ 2000 from 57.9 s to 20.4 s in step 7.
- **Memory:** two n × n bitsets (`Adj`, `Forced`): 1 MB at n = 2,000, 25 MB at n = 10,000.

## What can be improved

Most promising first:

Cheaper windows, windows that reach further and splits that stop early were step 7; restarts were step 9; see [the experiments log](BranchingSolverExperiments.md).

1. **Stats.** Done: `-solvers branching-debug` (see [Stats](#stats-what-each-part-did)). They are what removed `windowReach`, the cut checks and the split.
2. **Ablation and cutoffs.** Switching single stages off to measure each one (each technique is already its own solver; the per-stage `Config` lists were removed to keep the pipeline plain calls), a progress-based stall cutoff, a per-stage step budget, and `BENCHMARKS.md` with the ablation table.
3. **Cubic graphs.** The real wall. Ideas that address it directly, each a stage: edge probing (branch on an edge, propagate, delete it on contradiction; branchShift V7 tried this and dropped it for its cost, so it needs a budget), longer windows on a line stretch chosen by where pieces cluster.
4. **Hub graphs, few hubs.** For the 108 sparse hub graphs with at most 20 hubs, build the mesh into about k paths and choose exactly (Held–Karp over paths and hubs) which hub joins which pair of path ends. Considered and not pursued: it only works when the mesh comes out in the right number of paths, which is the cubic difficulty again.
5. **Bitmap graph on `Bitset`.** `graph.BitMap` could wrap the same bitset type, so `NewState` copies words instead of reading neighbours one by one.
