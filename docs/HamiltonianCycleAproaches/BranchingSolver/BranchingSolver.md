# Branching Solver

The project's Hamiltonian cycle heuristic. It keeps a path cover of the graph (one line and pieces off it), grows the line into a cycle with cheap moves, repairs it with exact searches on small windows, closes it with a full search over Pósa rotations, and starts over from other roots when it gets stuck. It's inexact: it never claims a cycle that isn't there, it proves "no" only with a real proof, and otherwise it says "not found".

Every technique it uses, under its standard name, with what measuring it showed: [BranchingSolverTechniques.md](BranchingSolverTechniques.md). How it got here, including the two solvers before it and every part that was tried and removed: [the change log](../changeLog.md).

Each technique is also a solver of its own (`reductions`, `pathCover`, `windows`, and the `posa` baseline), so what each one adds can be measured alone; the branching solver is their composition (see [Files](#files)).

## Design

- **One `State`,** and nothing in it that has to be repaired after a move. Anything derivable (depths, the BFS tree) is computed when a stage needs it and dropped afterwards.
- **Every idea is a stage:** `func(s *State) (progress bool)`, one small file each. Stages talk only through the `State`.
- **A plain Pósa solver** over the same `State` (`posa/`) is kept as the baseline.

## The answer

| Status | Meaning |
| --- | --- |
| `Found` | `Cycle` holds a Hamiltonian cycle; the tests check it edge by edge |
| `ProvenNone` | A real proof: a forcing contradiction |
| `NotFound` | Neither: the stages ran out of moves |

Through the dispatcher (`solvers.SolverFunc`) the answer is a `bool`, `true` only for `Found`. A caller that wants the status or the cycle passes an optional `*pathcover.Outcome` after the graph, and may pass the restart count after that. A vertex of degree ≤ 1 is an error, the early stop every Hamiltonian solver shares.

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
| `Stats` | What the run did (see [Stats](#stats-what-each-part-did)) |

`PieceOf` and `Pos` are the only index fields, and every line/piece helper in `pathCover/core/line.go` rewrites them as it moves vertices. That is what makes `take` O(m) instead of O(n²).

## The pipeline

```
NewState (every vertex its own piece)
degree ≤ 1 → error
solve:
    reduce, to a fixpoint:  propagate
    settled → done
    build, until settled or a pass makes no progress:
        bfsLine → extend → take → closeWindow → rotate → closeRotations → window
        stuck → start over from a root drawn from the seeded generator, up to `restarts` times
```

A pass runs the stages in order and **starts again from the first one after any progress**, so the cheap stages always run before the expensive ones. Reductions run once, before the build: they only remove edges and the build only moves vertices, so nothing the build does can enable a new reduction.

### Versions

| Version | CLI name | What |
| --- | --- | --- |
| `v1` (default) | `branching` | The pipeline above, as plain calls: `solve` (reduce, build) and `build`, each phase a loop over one `\|\|` chain |
| `debug_v1` | `branching-debug` | v1 that prints its stats (see [Stats](#stats-what-each-part-did)) |
| `dfs` | `branching-dfs` | v1 with each try's first line and pieces from a DFS tree (`pathcover.DfsLine`) instead of a BFS tree; same longest-path line and deepest-son chains, so only the tree differs |
| `notree` | `branching-notree` | v1 with no starting tree: every vertex starts as its own piece and `extend` starts the line at the root |

### Restarts

The starting line decides most of what the build stages can do, and it comes from one root. When the build gets stuck, `build` clears the line and the pieces (`State.Restart`) and builds again from another root, up to `restarts` times: an argument of every version (`RESTARTS` = 100 when it is left out, `-restarts` in the CLI).

- **Which roots:** the first try keeps the highest-degree root; each restart draws its root from `s.Rand`, seeded with 0, so a run is reproducible. Roots may repeat on small graphs.
- **What carries over:** the reduced graph and `FailedWindows`; the build never changes `Adj`, so a window that failed once fails again.

### Reductions (`reductions/core/`)

**`propagate`** (`propagate.go`, `forcing.go`): the rules every Hamiltonian cycle obeys, applied with a work queue until nothing changes:

- a vertex with 2 edges uses both, so they're forced;
- a vertex with 2 forced edges uses no other, so the rest are removed;
- the edge joining the two ends of a forced path that misses a vertex would close a short cycle, so it's removed.

A vertex left with < 2 edges, one with 3 forced edges, or a short forced cycle proves "no". Forced edges through every vertex are the cycle. The paths' ends and sizes live in a scratch struct rebuilt on every call.

### Build (`pathCover/core/`, `windows/core/`)

- **`bfsLine`** (`bfsLine.go`, `bfsChains.go`): only on an empty line. A BFS tree from the root; the line is the deepest branch through the root and the second deepest, and every other branch becomes a piece along its deepest son. `bfs.BfsTree` is minimal and immutable; the derivations (heights, chains) are functions in `pathCover/core`.
- **`extend`** (`extend.go`): append the longest stretch of a piece that touches the tail (or the head), cut to its farther end.
- **`take`** (`take.go`): insert a stretch of a piece between two consecutive line vertices whose off-line neighbours are in that piece. Per gap it records the lowest and highest index each piece reaches next to `L[i+1]`, so the best stretch is found in O(m) per pass.
- **`closeWindow`** (`closeWindow.go`): for a line with every vertex whose ends don't touch. The window is its first and last stretches (≤ 20 vertices together); an exact search looks for a path through them that starts next to the middle stretch's tail and ends next to its head. A line of ≤ 20 vertices is searched whole, as a cycle.
- **`rotate`** (`rotate.go`): a Pósa rotation at either end, preferring new ends with an off-line neighbour (or, on a complete line, one touching the other end). It never returns to an end already seen at the current line length.
- **`closeRotations`** (`closeRotations.go`): for a line with every vertex whose ends don't touch, once `rotate` has run out. A breadth-first search over every line that Pósa rotations at either end reach, one line per pair of ends (an n² bitset), until a line's ends touch. Unlike `rotate`, which follows one path of rotations, it tries them all: at most n²/2 lines, each O(n). When it fails no stage can move a complete line, so the try ends.
- **`window`** (`window.go`): for each piece, one window of ≤ 20 vertices: the piece, the line stretch around where it attaches, and other pieces touching that stretch. An exact search finds a path through all of it that keeps the stretch's inner ends and the pieces whole; the path replaces the stretch (`SpliceLine`), so the line grows by every piece in the window.

### Exact searches

`windows/core/`: `windowGraph.go`, `pathDfs.go`, `heldKarp.go`. The window becomes a small graph with one `uint32` neighbour mask per vertex.

- **Pieces as forced chains:** an inner piece vertex may only step to its two piece neighbours, which keeps pieces whole and prunes most paths.
- **Before searching:** a window where some vertex already has too few window edges (2, or 1 for a possible end) is turned down, and a window that already failed (same vertices, ends and inner piece vertices) is not searched again (`State.FailedWindows`).
- **≤ 12 vertices:** backtracking that cuts a branch as soon as an unvisited vertex has too few ways in and out left.
- **13–20 vertices:** Held–Karp. `reach[mask]` is the mask of vertices a path from vertex 0 over exactly `mask` can end at, one word per subset; the path is rebuilt by walking the table back. The 4 MB tables are reused through a `sync.Pool`.

### Why it always stops

- Reductions only remove edges.
- Every successful build stage but rotate and closeRotations makes the line longer, and the line never gets shorter. Rotate never revisits an end at the same line length, so it runs out. closeRotations visits each pair of ends once, and either closes the cycle or ends the try.
- The build starts over at most `restarts` times.
- Every long loop checks `ctx` every 2^16 steps (`State.Tick`).

## Files

Every technique is its own solver under `lib/solvers/hamiltonian/`, built like `posa`: the algorithm in `<name>/core/`, and the root holding only the dispatcher and its versions. `branchingSolver/v1.go` imports reductions, pathCover and windows and calls their stages by name (`reductions.Reduce`, `pathcover.Rotate`, `pathcover.CloseRotations`, `windows.Window`). Start reading there: `SolverV1`, `solve` and `build` are the whole pipeline, top to bottom.

| Where | File | What |
| --- | --- | --- |
| `pathCover/core/` | `state.go`, `bitset.go`, `line.go` | The path cover every solver works on (line and pieces), its bitsets, and the line and piece helpers; `CheckDegrees`, `CloseIfDone`, `Restart`, `Outcome` |
| | `stats.go` | `Stats`, `Moved` and `Count`: what a run did, counted into the State |
| | `result.go` | `Status`, `Outcome`, and the dispatcher adapters every solver uses: `WithOutcome`, and `WithRestarts` for the restart count |
| | `check.go` | `Check`: the State invariants the tests verify after a stage or a whole run |
| | `bfsLine.go`, `bfsChains.go` | The starting line and pieces from a BFS tree, and `DfsLine`, the same from a DFS tree |
| | `extend.go`, `take.go`, `rotate.go` | The deterministic moves, one function each |
| | `closeRotations.go` | `CloseRotations`: the breadth-first search over a complete line's Pósa rotations; only the branching solver runs it |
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
- **Against brute force** (n ≤ 12, several densities, random and planted, random root), for the BFS, DFS and no-tree starts: no false cycle, no false "no".
- **Reductions:** the graph left by the reductions has a cycle exactly when the original does (brute force on both).
- **Windows:** backtracking and Held–Karp agree on 440 random windows, and every path is checked.
- **Every root:** every known Hamiltonian graph closes from every root.
- **Each technique's solver** (`reductions`, `pathCover`, `windows`, `posa`) has the same set of its own: known graphs, brute force, degree ≤ 1, dispatcher and cancellation.

## How to benchmark it

The final comparison, from the repo root: every solver on default and sparse at 10 s and on all 1,001 FHCP graphs at 30 s, with stats for the three branching versions, into `backend/benchmark/runs/final-<date>/`:

```bash
tools/runFinal.sh                # 100 restarts
RESTARTS=1000 tools/runFinal.sh  # another count
```

Or one run by hand, from `backend/`:

```bash
make build cmd
./bin/cmd -graphs 0 -graph-output benchmark/data/default.jsonl -csv-output benchmark/runs/default.csv -solvers brute,branching -timeout-on 10s
./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -max-vertices 2000 -csv-output benchmark/runs/fhcp2000.csv \
  -solvers branching,posa,reductions,pathcover,pathcover-restarts,windows -restarts 100 -timeout-on 30s
```

### Stats: what each part did

`-solvers branching-debug` (version `debug_v1`, `branchingSolver/debug.go`) runs the same code as `branching`, with the same answers; `branching-dfs` and `branching-notree` print the same line. With `BRANCHING_STATS` set each prints one JSON line per graph to stderr:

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
| `moves` | How many times each stage made progress: `propagate`, `bfsLine` (`dfsLine` for `branching-dfs`), `extend`, `take`, `closeWindow`, `rotate`, `closeRotations`, `window` |
| | And events: `restart`; `memoSkip` (a window search skipped because it failed before); `dfsFound` / `hkFound` (which exact search found a path) |

On a timeout the line still holds the counts up to that point. The lines carry no graph id: lines without `error` match the CSV rows in order (`row_number() over ()` on both, with `set threads=1` in duckdb).

The counters are always on (one map increment per successful stage or search), so `branching` pays for them too; only the debug versions print them.

## Complexity

The solver is `propagate` once, then up to R + 1 tries (R = `restarts`) of the build, and the build interleaves three groups of stages. With n vertices, m edges, Δ the largest degree, w = 64 bits per word, P the number of pieces and C = 2^20 · 20 ≈ 2·10^7 (one Held–Karp search on the largest window):

```
T = T_propagate + (R + 1) · T_try
T_try ≤ T_pathCover + T_posa + T_window
```

| Part | Stages | Cost |
| --- | --- | --- |
| Reductions, once | `propagate` | O((n + m) · (n/w + Δ)) |
| Path cover | `bfsLine`, `extend`, `take` | O(n²/w + m) per call |
| Pósa rotations | `rotate`, `closeRotations` | O(n) per rotation, at most n per line length; `closeRotations` O(n³), once per try |
| Windows | `window`, `closeWindow` | Up to P searches of at most C each per `window` call; one per `closeWindow` call |

The parts don't simply add: a stage that makes progress starts the pass over, so the cheap stages run again after every success. One try costs at most O(n² · (n²/w + m) + n³ + n · P · C): polynomial in n, with a large constant from the windows. The derivation, stage by stage, is in [BranchingSolverTechniques.md](BranchingSolverTechniques.md#complexity).

## Results

The final run: `tools/runFinal.sh` on 2026-12-12 with 100 restarts, every solver in its own process and all of them in parallel, so times are rough (`backend/benchmark/runs/final-2026-12-12_021246/`). `branching` here is `branching-debug`, the same code with stats.

**Seeded sets** (ground truth: brute force). No solver claimed a cycle that isn't there, on any dataset.

| Solver | default: found of 2,816 | sparse: found of 1,718 | sparse: total time |
| --- | --- | --- | --- |
| `brute` | 2,816 | 1,718 | 11.8 s |
| `held` | 2,816 | 1,718 | 1,571 s (median 73 ms) |
| `branching`, `branching-dfs`, `branching-notree` | 2,816 | 1,718 | 3.6–4.1 s |
| `pathcover-restarts` | 2,816 | 1,717 | 1.3 s |
| `windows` | 2,781 | 1,419 | 8.5 s |
| `pathcover` | 2,720 | 1,519 | 0.06 s |
| `posa` | 2,631 | 1,395 | 0.4 s |
| `reductions` | 1,387 | 1,130 | 0.03 s |

Held–Karp is about 130× slower than brute force on sparse: its O(2^n · n) doesn't depend on the edges, while brute force only branches over neighbours (about 2^n at degree 3).

**FHCP** (1,001 graphs, every one Hamiltonian; 30 s per graph):

| Solver | Found | ≤ 2000 vertices (338) | > 2000 vertices (663) | Timeouts | Largest found |
| --- | --- | --- | --- | --- | --- |
| `branching` | **274** | **239** | 35 | 322 | 7,042 |
| `pathcover-restarts` | 171 | 127 | 44 | 268 | 6,598 |
| `branching-dfs` | 73 | 71 | 2 | 477 | 2,576 |
| `branching-notree` | 49 | 47 | 2 | 227 | 2,096 |
| `pathcover` | 27 | 20 | 7 | 0 | 4,654 |
| `reductions` | 11 | 11 | 0 | 0 | 1,123 |
| `posa` | 1 | 1 | 0 | 608 | 416 |
| `windows` | 0 | 0 | 0 | 0 | — |

- **More than the sum of its parts:** on FHCP ≤ 2000 the five part solvers together find 139 graphs; `branching` finds 239, 102 of them found by no part. The 2 the parts find and it doesn't are timeouts. Over 2000 vertices it's the other way round: see [Large graphs](#large-graphs-over-2000-vertices).
- **The BFS tree:** BFS line 274, DFS line 73, no tree 49. DFS and no tree find 4 graphs each that BFS doesn't.
- **How graphs close:** `closeRotations` 230, `rotate` 22, `propagate` 11, `closeWindow` 11.
- **Restarts:** 195 of the 274 closed on the first try, 63 needed 1–10 restarts and 16 needed 11–53. 1,000 restarts instead of 100 (measured before `closeRotations`) found 18 more graphs, and every miss then ran to the timeout, so the count stays at 100.
- **Run to run:** a dedicated FHCP ≤ 2000 run the day before (fewer processes in parallel) found 240 with 14 timeouts, against 239 and 15 here. Before `closeRotations` the same code found 141.

| FHCP, by kind | ≤ 2000: graphs | Found | Gave up | Timeouts | > 2000: graphs | Found | Gave up | Timeouts |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Dense (average degree > 10) | 11 | 11 | 0 | 0 | 0 | | | |
| Degrees 3 and 4 | 181 | 178 | 0 | 3 | 133 | 35 | 0 | 98 |
| Cubic | 53 | 50 | 0 | 3 | 35 | 0 | 0 | 35 |
| Min degree 2 with hubs, or min degree 4 | 93 | 0 | 84 | 9 | 495 | 0 | 321 | 174 |

"Gave up" is all 100 restarts used without a cycle; a timeout is the 30 s running out first. The kinds come from `tools/fhcpMeta.sh`, which writes each graph's size and min/max degree to `benchmark/data/fhcp-meta.csv` for joining with a run.

### Misses

- **Sparse hub graphs** (529 of the 1,001 FHCP graphs): most are a 3-regular mesh where every vertex also has one edge to a hub. A cycle passes each of the k hubs once, so the mesh must be covered by exactly k hub-to-hub paths: the cubic problem again, with the extra demand that every path ends at the right hubs. Building one long line aims at the wrong shape, and re-rooting doesn't change that. 421 of them have more than 20 hubs, too many to glue k paths exactly. Of the 84 FHCP ≤ 2000 hub graphs the solver gave up on, only 8 ever had a complete line.
- **Cubic and degree 3–4 graphs:** none is given up on any more; every miss ran out of time with a complete line. Before `closeRotations`, every one of their 101 misses on FHCP ≤ 2000 had a complete line that never closed.
- **Speed against brute force:** on the small seeded graphs brute force is 10–25× faster at the median. The solver pays off where brute force blows up.

### Large graphs (over 2000 vertices)

`branching` finds 35 of the 663, against 239 of the 338 smaller ones. The misses fall into two groups, one per kind of graph, and neither is the other's cause:

1. **Hub graphs: the structure** (495 of the 663, none found). 321 gave up after all 100 restarts, in 8.7 s at the median: every try is cheap and every try stalls, the longest line reaching about 39% of the vertices (median) and never all of them. The other 174 timed out with lines of about 54%. This is the hub-graph wall above at a larger size: more time or more restarts don't change it.
2. **Cubic and degree 3–4: the cost** (168 graphs, 35 found). None is given up on; all 133 misses timed out, **every one with a complete line, on its first try** (median 0 restarts). The line was built and the time ran out while closing it. Once the line is complete, the only expensive stage left is `closeRotations` (the stats count a stage only when it succeeds, so they can't show this directly), and it may build up to n²/2 lines of n vertices each: O(n³), about 2.7·10¹⁰ steps at 3,000 vertices. The 35 found also barely fit: median 20 s of the 30, none after more than one restart.

So on large graphs the restarts, the solver's biggest gain, never get used: the hub graphs use them all and still fail, and the others get one try. That is also why `pathcover-restarts` finds more of them (44, all cubic or degree 3–4): without `closeRotations` or windows its tries are cheap, so it tries many roots in 30 s and sometimes one closes with `rotate` alone. Every one of the 23 large graphs it finds and `branching` misses is a `branching` timeout.

### Costs

- **Restarts on graphs it can't close:** up to `restarts` + 1 builds. On the seeded sets that's at most a few ms; on FHCP a miss at 100 restarts takes about 2 s (median, about 19 ms per try).
- **`closeRotations` on large graphs:** one search on a complete line of about 2,000 vertices can take 20 s. Graphs the old code closed in under 0.5 s after a few cheap restarts now close in one deep search on the first try: on the 139 graphs found both before and after, 93 s → 494 s in total. Capping the search at 4·n lines saved that time but lost 95 graphs, so it isn't capped.
- **Windows:** a failed window search is remembered and never repeated, and the Held–Karp tables are reused.
- **Memory:** two n × n bitsets (`Adj`, `Forced`): 1 MB at n = 2,000, 25 MB at n = 10,000. `closeRotations` adds an n² bitset of pairs of ends and its queue of lines: at most 120 MB per process measured on FHCP ≤ 2000, 560 MB at about 8,000 vertices.

## What can be improved

1. **Hub graphs, few hubs.** The real wall now. For the 108 sparse hub graphs with at most 20 hubs, build the mesh into about k paths and choose exactly (Held–Karp over paths and hubs) which hub joins which pair of path ends. It only works when the mesh comes out in the right number of paths.
2. **Large cubic and degree 3–4 graphs.** The deep rotation search is what closes them, and also what runs out of time: all 133 such misses over 2000 vertices had a complete line on the first try. A cheaper closing (a rotation search that copies a stretch instead of the whole line, or a cap that grows with the restarts) would give them more tries; a flat cap at 4·n lost 95 smaller graphs. A longer timeout helps mainly these: the hub graphs that time out are far from a complete line.
3. **Bitmap graph on `Bitset`.** `graph.BitMap` could wrap the same bitset type, so `NewState` copies words instead of reading neighbours one by one.
