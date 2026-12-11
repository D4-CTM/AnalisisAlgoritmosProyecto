# Branching Solver

The final Hamiltonian cycle solver of the project: one clean rewrite of the ideas that worked in [branch & prune](../BranchPruner/BranchPruneIdea.md) (BFS tree, take, give) and [branch shift](../BranchShift/BranchShift.md) (rotations, windows, cuts, propagation), built so that every idea is a small stage that can be switched off. It's inexact: it never claims a cycle that isn't there, it proves "no" only with a real proof, and otherwise it says "not found". Each step, what it tried to fix and what it measured: [BranchingSolverExperiments.md](BranchingSolverExperiments.md). A 10-minute route through the code, for explaining it: [BranchingSolverWalkthrough.md](BranchingSolverWalkthrough.md).

## Why a rewrite

Both earlier solvers grew by adding layers to a tree structure, and both paid for it:

- **Maintained fields.** branchPruner's `BfsTree` and branchShift's `DfsTree` carried depths, labels, branch ids and lowpoints that every move had to keep in step, or that went stale. Most of the cost and most of the bugs were there.
- **Layers on layers.** Each fix for the FHCP graphs added one more mechanism, until it was hard to tell which ones still paid for themselves.

branchingSolver keeps the ideas and drops the bookkeeping:

- **One `State`,** and nothing in it that has to be repaired after a move. Anything derivable (depth, lowpoints, forced paths, the BFS tree) is computed when a stage needs it and dropped afterwards.
- **Every idea is a stage:** `func(s *State) (progress bool)`, one file of 50–100 lines. Stages talk only through the `State`, so any of them can be left out to measure what it's worth.
- **A plain Pósa solver** over the same `State` (`posa/`, its own solver) is kept as the baseline.

## The answer

| Status | Meaning |
| --- | --- |
| `Found` | `Cycle` holds a Hamiltonian cycle; the tests check it edge by edge |
| `ProvenNone` | A real proof: forcing contradiction, cut vertex, 2-vertex cut with 3+ sides, or a split child with one of those |
| `NotFound` | Neither: the stages ran out of moves |

Through the dispatcher (`solvers.SolverFunc`) the answer is a `bool`, `true` only for `Found`. A caller that wants the status or the cycle passes an optional `*branchingsolver.Outcome` after the graph, as AGENTS.md describes. A vertex of degree ≤ 1 is an error, the early stop every Hamiltonian solver shares.

## The state

`share/state.go`. Adjacency is a bitset per vertex (`share/bitset.go`): O(1) edge tests, n²/8 bytes in all.

| Field | What it holds |
| --- | --- |
| `Adj` | The edges still usable. Reductions remove edges; nothing adds them |
| `Forced` | Edges every Hamiltonian cycle must use, a subset of `Adj` |
| `Line` | The path being grown into the cycle |
| `Pieces` | Paths off the line; a lone vertex is a piece of length 1. Line and pieces together cover every vertex |
| `PieceOf`, `Pos` | For each vertex: which piece it's in (`NoIndex` when on the line), and its index on the line or in its piece. Both lookups are O(1) |
| `Root` | Where the line is built from: the vertex of highest degree, unless `Config.Root` says otherwise |
| `Status`, `Cycle` | The answer once a stage settles it |
| `Label` | Maps each vertex to the vertex of the parent graph, for the children of a split |
| `RotatedEnds`, `RotatedAt` | The ends rotations have produced since the line last changed length |
| `FailedWindows` | Window searches that found no path; the build never changes `Adj`, so they are never run again |
| `Rand` | The only source of randomness, so a seed fixes the run (the Pósa baseline uses it; the branching solver is deterministic) |

`PieceOf` and `Pos` are the only index fields, and every line/piece helper in `share/line.go` rewrites them as it moves vertices. That was the price of making take O(m) instead of O(n²).

## The pipeline

```
NewState (every vertex its own piece)
degree ≤ 1 → error
solve:
    reduce, to a fixpoint:  propagate → cutVertex → twoCut
    settled → done
    a 2-vertex cut with ≥ 2 vertices per side → split: solve on each side, stitch → done
        (the smaller side not found → only the bigger side's reductions, then build here)
    build, until settled or a pass makes no progress:
        bfsLine → extend → take → give → closeWindow → rotate → window → windowReach
        stuck → start over from the vertex farthest from every root tried so far, up to Config.Restarts (100) times
```

In both phases a pass runs the stages in order and **starts again from the first one after any progress**, so the cheap stages always run before the expensive ones. The phases are separate because reductions only remove edges and build stages only move vertices: nothing the build does can enable a new reduction, so the cut checks run once instead of on every pass.

### Restarts

The starting line decides most of what the build stages can do, and it comes from one root. When the build gets stuck, `solve` clears the line and the pieces and builds again from another root, up to `Config.Restarts` times (and at most n − 1).

- **Which roots** (`farthestRoot`, `bfsLine.go`): the first try keeps the highest-degree root; each restart takes the vertex farthest, by BFS distance, from every root tried so far, the lowest label on a tie. This is farthest-first traversal (Gonzalez, 1985): the tries spread over the whole graph, which is what makes restarts work (choosing roots by how good their starting line looks clusters them and did worse, step 11). It costs one BFS per restart.
- **No repeats:** a tried root is at distance 0, so it never comes back; once every vertex has been a root the restarts stop. The build is deterministic, so a repeat could only fail again.
- **What carries over:** the reduced graph and `FailedWindows`; the build never changes `Adj`, so a window that failed once fails again.

### Reductions

- **`propagate`** (`propagate.go`, `forcing.go`): the rules every Hamiltonian cycle obeys, applied with a work queue until nothing changes:
  - a vertex with 2 edges uses both, so they're forced;
  - a vertex with 2 forced edges uses no other, so the rest are removed;
  - the edge joining the two ends of a forced path that misses a vertex would close a short cycle, so it's removed.

  A vertex left with < 2 edges, one with 3 forced edges, or a short forced cycle proves "no". Forced edges through every vertex are the cycle. The paths' ends and sizes live in a scratch struct rebuilt on every call.
- **`cutVertex`** (`cutVertex.go`): a disconnected graph or a cut vertex proves "no". One DFS with Hopcroft–Tarjan lowpoints (`lowpoints.go`).
- **`twoCut`** (`twoCut.go`): pairs `{a, b}` that cut off a DFS subtree (type-1 separation pairs: the subtree reaches above `b` at exactly one vertex `a`). With 3+ sides, "no". With 2 sides, a cycle goes `a → side → b → other side → a`, so it never uses the edge `a–b`, which is removed. Type-2 pairs (a stretch of a tree path) aren't searched; that only means missed cuts, never a wrong answer.

### Split and stitch

`split.go`. After the reductions, the most balanced remaining 2-vertex cut, among the same type-1 pairs, with at least 2 vertices on each side so each child is smaller:

- **Each side becomes a child `State`:** the side, `a`, `b`, and a dummy vertex joined only to `a` and `b`. The dummy has degree 2, so a child cycle must use `a–dummy–b`, and what's left is an `a → b` path through the side. The graph has a cycle exactly when both children do.
- **Each child runs the whole pipeline** (`solve`), so it can split again. The smaller child goes first.
- **Early stop:** if the smaller child is not found, the graph can't be found through the split. The bigger child then only runs its reductions (a proof there still proves "no"), and the graph goes on to its own build, so a failed split costs about as much as not splitting.
- **Stitch:** drop the dummies; the two `a → b` paths, one reversed, make the cycle. A child proven "no" proves the graph "no".

### Build

- **`bfsLine`** (`bfsLine.go`, `utilities/bfsChains.go`): only on an empty line. A BFS tree from the root; the line is the deepest branch through the root and the second deepest, and every other branch becomes a piece along its deepest son. `bfs.BfsTree` is minimal and immutable; the derivations (heights, chains) are functions in `utilities`.
- **`extend`** (`extend.go`): append the longest stretch of a piece that touches the tail (or the head), cut to its farther end.
- **`take`** (`take.go`): insert a stretch of a piece between two consecutive line vertices whose off-line neighbours are in that piece. Per gap it records the lowest and highest index each piece reaches next to `L[i+1]`, so the best stretch is found in O(m) per pass.
- **`give`** (`give.go`): join two pieces whose ends touch.
- **`closeWindow`** (`closeWindow.go`): for a line with every vertex whose ends don't touch. The window is its first and last stretches (≤ 20 vertices together); an exact search looks for a path through them that starts next to the middle stretch's tail and ends next to its head. A line of ≤ 20 vertices is searched whole, as a cycle.
- **`rotate`** (`rotate.go`): a Pósa rotation at either end, preferring new ends with an off-line neighbour (or, on a complete line, one touching the other end). It never returns to an end already seen at the current line length.
- **`window`** (`window.go`): for each piece, a window: the piece, the line stretch around where it attaches, and other pieces touching that stretch. An exact search finds a path through all of it that keeps the stretch's inner ends; the path replaces the stretch (`SpliceLine`), so the line grows by every piece in the window. Each piece gets a window of ≤ 12 vertices first (backtracking), then one of ≤ 20 (Held–Karp).
- **`windowReach`** (`windowReach.go`): only once every plain window failed. A 20-vertex window that also takes in pieces touching the pieces already in it, so a piece with no line neighbour near the stretch can get in. Pieces whose window gains nothing over the plain one are skipped.

### Exact searches

`windowGraph.go`, `pathDfs.go`, `heldKarp.go`. The window becomes a small graph with one `uint32` neighbour mask per vertex.

- **Pieces as forced chains first:** an inner piece vertex may only step to its two piece neighbours, which keeps pieces whole and prunes most paths. If that finds nothing, the search is retried with pieces free.
- **Before searching:** a window where some vertex already has too few window edges (2, or 1 for a possible end) is turned down, and a window that already failed (same vertices, ends and inner piece vertices) is not searched again (`State.FailedWindows`).
- **≤ 12 vertices:** backtracking that cuts a branch as soon as an unvisited vertex has too few ways in and out left.
- **13–20 vertices:** Held–Karp. `reach[mask]` is the mask of vertices a path from vertex 0 over exactly `mask` can end at, one word per subset; the path is rebuilt by walking the table back. The 4 MB tables are reused through a `sync.Pool`.

### Why it always stops

- Reductions only remove edges.
- Every successful build stage but rotate makes the line longer or the piece count smaller (give), and the line never gets shorter. Rotate never revisits an end at the same line length, so it runs out.
- A split's children are strictly smaller than the parent.
- The build starts over at most `Config.Restarts` times.
- Every long loop checks `ctx` every 2^16 steps (`State.Tick`).

## Files

`lib/solvers/hamiltonian/branchingSolver/`, one folder per role, each its own Go package. The root holds the version and the dispatcher, as in `bruteForce` and `heldKarp`. Start reading at `core/solver.go`: `Solve` is the whole pipeline, top to bottom (reduce, split, build). What the solver shares with the Pósa baseline lives in `lib/solvers/hamiltonian/share/`, and the baseline itself in `lib/solvers/hamiltonian/posa/`.

| Where | File | What |
| --- | --- | --- |
| `branchingSolver/` | `dispatcher.go` | `GetSolver`: version `v1` (the default) |
| | `v1.go` | `SolverV1`: `core.Solve` with `core.DefaultConfig`. A new version is a `v2.go` with its own `Config` |
| `branchingSolver/core/` | `solver.go` | `Solve` and its three steps, `repeat` (the stage loop), `Stage`, `Config`, `DefaultConfig` (the two stage lists) |
| | `propagate.go`, `forcing.go` | Forced-edge propagation: the rules, and their scratch bookkeeping |
| | `cutVertex.go`, `twoCut.go` | The cut proofs |
| | `split.go` | Split at a 2-vertex cut, stitch the children |
| | `bfsLine.go` | The starting line and pieces |
| | `extend.go`, `take.go`, `give.go`, `rotate.go` | The cheap moves, one function each |
| | `window.go`, `windowReach.go`, `closeWindow.go` | The window stages |
| `branchingSolver/utilities/` | `bfsChains.go` | Heights and chains of a BFS tree, for the starting line |
| | `lowpoints.go` | DFS lowpoints, for the cut checks and the split |
| | `windowGraph.go`, `pathDfs.go`, `heldKarp.go` | The window graph and its exact searches |
| `share/` | `state.go`, `bitset.go`, `line.go` | The state, its bitsets, and the line and piece helpers; `CheckDegrees`, `CloseIfDone`, `Outcome` |
| | `result.go` | `Status`, `Outcome`, and `WithOutcome`, the dispatcher adapter both solvers use |
| | `check.go` | `Check`: the State invariants the tests verify after every stage |
| | `testgraphs/` | Graphs and checks the tests of every package share |
| `posa/` | `dispatcher.go`, `v1.go` | The Pósa baseline (`-solvers posa`): random extensions and rotations on the same `State`, at most 10·n² steps |

## Tests

Next to the code they test, in each package; run them all with `tools/testBranching.sh` (`--full` for the long ones):

- **`share.Check`** after every stage of every test run: line and pieces are paths in `Adj`, cover every vertex once, and the index fields match.
- **Known graphs:** K4, K6, C5, C8, house, Petersen, two triangles, 2-cut graphs; each across matrix, list and bitmap.
- **Against brute force** (n ≤ 12, several densities, random and planted, random root): no false cycle, no false "no".
- **Reductions:** the graph left by the reductions has a cycle exactly when the original does (brute force on both).
- **Windows:** backtracking and Held–Karp agree on 440 random windows, and every path is checked.
- **Split:** random graphs built around a cut `{0, 1}` against brute force.
- **Every root:** every known Hamiltonian graph closes from every root.

## How to benchmark it

From `backend/`:

```bash
make build cmd
# Seeded datasets, with brute force for the ground truth
./bin/cmd -graphs 0 -graph-output benchmark/data/default.jsonl -csv-output benchmark/runs/default.csv -solvers brute,branching -timeout-on 10s
./bin/cmd -graphs 0 -graph-output benchmark/data/sparse.jsonl  -csv-output benchmark/runs/sparse.csv  -solvers brute,branching -timeout-on 10s
# FHCP (tools/downloadFhcp.sh), graphs of at most 2000 vertices
./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -max-vertices 2000 -csv-output benchmark/runs/fhcp2000.csv -solvers branching -timeout-on 30s
```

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

### The whole FHCP set

Not run yet with step 9. Step 6, on all 1,001 graphs (66 to 9,528 vertices) at 30 s: 51 found, 10 timeouts (all sparse graphs of 5,053–8,544 vertices), 1,346 s in all. On graphs over 5,000 vertices one try took a median of 3.1 s, so 100 restarts won't fit in 30 s there.

### Hits

- **Small and medium random graphs:** every Hamiltonian graph of both seeded sets. With ≤ 20 vertices, a complete line gets an exact cycle search (`closeWindow`), and restarts take care of the few lines that start badly.
- **Proofs.** Forcing, cut vertices and 2-cuts settle most graphs without a cycle in a few microseconds.
- **FHCP, dense graphs:** all 11 (near-complete, average degree 200–560, with a few degree-2 vertices).
- **FHCP, cubic and degree 3–4 graphs:** 128 of 234. The starting line, which comes from one root, decides most of what the stages can do; restarts from other roots are what made these work.

### Misses

- **FHCP, hub graphs:** 0 of 93. Degree-2 and 3 vertices around a few hubs of degree 100–1,000 (average degree 3–7), or min degree 4. Re-rooting doesn't help them. A backtracking search on forced edges found 12 of 26 of them in an experiment (steps 8 and 10), but its cost is exponential and only the timeout bounds it, so it was left out.
- **FHCP, cubic and degree 3–4:** 106 of 234 missed. The windows (20 vertices) are local and the line's mistakes are global.
- **Speed against brute force:** on these small graphs brute force is 10–25× faster at the median. The solver pays off where brute force blows up.

### Costs

- **Restarts on graphs it can't close:** up to 101 builds. On the seeded sets that's at most a few ms (the slowest sparse run, a graph with no cycle that no reduction proves, took 164 ms); on FHCP the misses take a median of about 2 s, and graphs of 1,500+ vertices where one try costs ~0.3 s hit the timeout.
- **Windows:** a failed window search is remembered and never repeated, the Held–Karp tables are reused, and small windows go first; together they cut FHCP ≤ 2000 from 57.9 s to 20.4 s in step 7.
- **Memory:** two n × n bitsets (`Adj`, `Forced`): 1 MB at n = 2,000, 25 MB at n = 10,000.

## What can be improved

Most promising first:

Cheaper windows, windows that reach further and splits that stop early were step 7; restarts were step 9; see [the experiments log](BranchingSolverExperiments.md).

1. **Stats.** A benchmark entry with the status (`provenNone` vs `notFound`), which stage closed the cycle, line length at the end, splits and windows tried. Today proofs and splits are only inferred from times.
2. **Ablation and cutoffs.** A `-disable` flag over stage names (the `Config` lists already allow it), a progress-based stall cutoff, a per-stage step budget, and `BENCHMARKS.md` with the ablation table.
3. **Cubic graphs.** The real wall. Ideas that address it directly, each a stage: edge probing (branch on an edge, propagate, delete it on contradiction; branchShift V7 tried this and dropped it for its cost, so it needs a budget), longer windows on a line stretch chosen by where pieces cluster, and type-2 separation pairs for more splits.
4. **Bitmap graph on `Bitset`.** `graph.BitMap` could wrap the same bitset type, so `NewState` copies words instead of reading neighbours one by one.
