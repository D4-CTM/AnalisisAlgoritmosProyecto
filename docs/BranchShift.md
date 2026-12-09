# Branch Shift

A Hamiltonian cycle solver that goes back to the core of [branch & prune](BranchPruneIdea.md), built on a DFS tree instead of a BFS tree. It grows **one line** from the root by shifting stretches of other branches into it, and closes it when its tail touches the root. It's a heuristic: `true` is always a real cycle, `false` means "not found". Background (Dirac, Pósa rotations, cuts): [HamiltonianCycle.md](HamiltonianCycle.md). Names of every algorithm and rule used here, with sources: [BranchShiftReferences.md](BranchShiftReferences.md).

## Why a new solver

`branchPruner` reached 100% on the generated datasets, but through layers added one at a time: take and give, extension, closing search, repair, forced edges. On the community graphs (FHCP) it ran into the same wall again and again: lines that need two or more edges changed at once. branchShift strips it back to the formula, to find out what the core moves can do on their own and where exactly they stop.

What changes with a DFS tree:

- **Every non-tree edge joins a vertex to one of its ancestors.** There are no edges between sibling branches, so the BFS "tug of war" (two branches passing a stretch back and forth) can't happen in the fresh tree.
- **The tree starts as a long line.** The DFS follows one path as deep as it goes, so the root's branch is already long, and degree-2 chains stay whole instead of being split between two branches.
- **Rotations are always there.** A leaf has degree ≥ 2, so it always has an edge back to an ancestor: exactly the shape of a Pósa rotation.

## The tree: `DfsTree`

`lib/structures/dfs/dfsTree.go`. `RunDfs(g, root, req)` builds it in one pass.

| Field | What it holds | Kept by moves |
| --- | --- | --- |
| `Adj` | Every neighbour of each vertex. Moves read targets from it, so the tree never needs the graph | Never changes |
| `Sons`, `Parent` | The tree. The first son continues its parent's branch | Yes |
| `Branch`, `BranchCount` | Branch ids. The first son keeps its parent's branch; every later son starts a new one. The root's branch is the **line** | Yes |
| `Back` | Each vertex's back edges (neighbours that are ancestors) | No |
| `Num`, `Order` | Preorder: the order the DFS reached each vertex, and the inverse. Ancestors always have smaller numbers; `len(Order) < n` means disconnected | No |
| `Size` | Subtree size. The subtree of `v` is `Order[Num[v] : Num[v]+Size[v]]` | No |
| `Low1`, `Low2` | The smallest and second smallest `Num` that `v`'s subtree reaches (itself, or any vertex a back edge from it lands on) | No |

The fields marked "No" are a **snapshot of the fresh DFS**. Only the cut search (`CutVertex`) reads them, and it runs before any move; a piece that needs them again gets a fresh DFS (O(n + m)) instead of a repair, so nothing cascades.

`Low1`/`Low2` are what make cuts cheap: for a son `r` of `b`, `{Order[Low1[r]], b}` is a 2-vertex cut when `Low1[r] < Num[b] ≤ Low2[r]` (the subtree reaches above `b`, but only one place). With `Low1[r] ≥ Num[b]`, `b` is a cut vertex and there is no cycle. `CutVertex()` runs that test (and, for the root, "two or more sons"), so `V1` answers a real "no" before the walk.

## The moves

All of them are methods of `DfsTree`. None of them detaches anything: whatever hangs from a moved vertex moves with it, so after every move the tree is still a spanning tree. That's why branchShift has no **give**: in the BFS version give put back the pieces a take cut off, and here no take cuts any off.

### Take: `TryMove(beg, end, targetBeg, targetEnd)`

Inserts the stretch `targetBeg … targetEnd` of one branch between `beg` and its son `end`. The caller picks the targets from `Adj`.

```
before                                  after
z ─ y ─ …                               z ─ c ─ b ─ a ─ y ─ …
p ─ a ─ b ─ c ─ rest                    p                rest still hangs from c
```

- It removes two tree edges (`z–y`, and `p–a` above the stretch) and adds two graph edges (`z–c`, `a–y`).
- When `targetEnd` is above `targetBeg`, it reverses the stretch first (`rotate`).
- It finds which target is higher by climbing from both at once (`stretch`), so it needs no depth.
- It refuses, leaving the tree untouched, when `end` isn't `beg`'s son, a target is `beg` or `end`, the targets aren't one stretch, or the stretch holds an ancestor of `beg`: removing it would cut `beg` off the root.

### Hang: `Hang(tail, x)`

Hangs `x` and the rest of its branch below it under the line's tail. When `x` ends its branch, the stretch from the branch's top down to `x` goes instead, reversed. This is the BFS doc's "take under a leaf".

### Rotate: `RotateTail(b)`

A Pósa rotation on the line: `b → s … t` with `t ~ b` becomes `b → t … s`, and `s` is the new tail. The line keeps its vertices; only its tail changes, and with it the edges available to hang things.

### Splice: `Splice(path)`

Puts a whole path on the line at once, for the window repair: `path` starts on a line vertex, holds the line stretch from there to its last line vertex plus vertices off the line, and replaces that stretch.

```
before                                  after
0 → 1 → 2 → 3 → 4                       0 → 1 → 5 → 6 → 2 → 3 → 4
        2 → 6 → 5     (5 ~ 1)           Splice([1, 5, 6, 2])
```

- Only the parents of path vertices change, so whatever hangs from them moves with them and the tree stays spanning.
- The path ends on the stretch's last line vertex, so what followed it stays attached. When the stretch reaches the tail, the path may end anywhere.
- A vertex taken from the middle of another branch leaves the part below it as its own branch, with a new id (as `TryMove` does with `rest`).
- It refuses, leaving the tree untouched, when the path doesn't start on the line, skips a line vertex, starts below one of its own line vertices, ends off the line before the tail, repeats a vertex, or steps along a non-edge.

### The line as an array: `Line()`

Returns the line from the root down (`line`) and each vertex's position on it (`pos`, with `line[pos[v]] == v`, or `OFF_LINE` for a vertex off the line). It reads only `Sons` and `Branch`, so it holds after any move. Windows and line division index into it: "is `x` on the line, and where" is one lookup.

### Forced edges

`IsForceEdge(v)` is true when `v` has degree 2: a cycle must use both of its edges. Take and rotate leave an edge alone when either end has degree 2.

## The walk: `V1`

`lib/solvers/hamiltonian/branchShift/v1.go`. The line starts at vertex 0, the DFS root.

```
DFS from 0 (disconnected → false)
a cut vertex → false
repeat:
    take: along the line, insert stretches of other branches between each vertex and its son
    hang: if the line isn't complete, hang a branch that touches the tail under it
    the line grew → forget the seen tails, repeat
    the line holds every vertex and its tail touches the root → true
    rotate the tail to one not seen since the line last grew; none left → false
```

Only the line takes; other branches never take from each other. A stretch that joins the line never leaves it, so:

- **It always stops.** The line grows at most n times, and between two growths each tail is tried at most once.
- **No tug of war.** Nothing can pass a stretch back.

## Window repair: `V2`

`lib/solvers/hamiltonian/branchShift/v2.go`. V2 is V1's walk with one more step: where V1 stops as `stuck`, V2 calls `repair`, and on success forgets the seen tails and keeps walking. V1 and V2 share `run` (the DFS and the cut checks) and `walk`; a flag turns the repair on.

```
    rotate the tail to one not seen since the line last grew; none left →
        line incomplete: repair placed a vertex → forget the seen tails, repeat
        line complete: closeWindow rewired its last stretch → repeat (it closes)
        else → false
```

`repair` tries each vertex `x` off the line that touches it:

- **The window** is the line stretch from x's first to its last neighbour on the line (`Line()`'s `pos`), plus `x`.
- **The search** is `hamiltonianPath`: a path from the window's first line vertex to its last through all of it, using only edges between window vertices. When the window reaches the tail, the path may end anywhere (`ANY_END`). The head never moves: the window's first vertex stays where it is.
- **The splice** puts the path on the line (`Splice`). What hung from `x` moves with it.
- **No path:** the window widens by one line vertex at each end, up to `MAX_WINDOW` (12) vertices, `x` included. Then the next `x`.

The search is exact inside the window, so it finds lines that need several edges changed at once, which no single take, hang or rotation reaches. Answers stay right: only real paths are spliced in. It still always stops: each repair adds a vertex to the line.

### Closing window: `closeWindow`

For a line that holds every vertex but whose tail doesn't touch the root. The head is pinned to the root, so only the end of the line can change:

- **The window** is the line's last stretch, `line[lo … tail]`, starting with its last two vertices.
- **The search** is `hamiltonianPath` from `line[lo]` through the whole stretch, ending on each neighbour of the root in it in turn.
- **The splice** puts the path on the line, which now ends next to the root, and the walk's next pass closes it.
- **No path:** the window widens backwards by one line vertex, up to `MAX_WINDOW` vertices. Then the walk stops as `stuck`.

## Splitting at 2-vertex cuts: `V3`

`lib/solvers/hamiltonian/branchShift/v3.go`. V3 is V2 with one more check before the walk: a 2-vertex cut `{a, b}` from `CutPair()` (the `Low1`/`Low2` test above, keeping only cuts with at least 2 vertices on each side, so each piece is smaller than the graph).

- **3 or more sides** (`sides`): no cycle. A cycle passes `a` and `b` once each, so it crosses between at most two sides. The stats say `tough`.
- **2 sides:** a cycle crosses from one side to the other through `a` and back through `b`, so it exists exactly when each side has a path from `a` to `b` through it. `piece` builds that as a cycle problem: the side, `a`, `b`, and a dummy vertex joined only to `a` and `b`. `splitAt` solves each piece with `run`, which splits it again when it can, and answers true only when both have a cycle.

```
DFS from 0 (disconnected → false)
a cut vertex → false
a 2-vertex cut: 3+ sides → false; 2 sides → solve both pieces the same way, true if both are
walk, as V2
```

Each piece gets a fresh DFS, so the snapshot fields are right for its own cut search. Splitting only happens before the walk: the walk itself never splits.

## Warnsdorff DFS: `V4`

`lib/solvers/hamiltonian/branchShift/v4.go`. V4 is V3 on a different DFS tree: `RunWarnsdorff` instead of `RunDfs`, for the graph and for every piece a split leaves. Everything else is V3.

At each step the DFS goes on to the unvisited neighbour with the **fewest unvisited neighbours** of its own (Warnsdorff's rule, first on a tie). Vertices about to be cut off get visited while they still can be, so the first branch, the line, runs into a dead end later. `fillDfs` takes a `free` count of unvisited neighbours per vertex for it; with `free` nil it takes sons in neighbour order, as before.

Why: on FHCP the plain DFS line held 1–2% of the graph on graphs over 1000 vertices (see [Why FHCP gets nothing](#why-fhcp-gets-nothing)), and 93% of what stayed off the line never touched it. On small random graphs the Warnsdorff line is about 17% longer.

### Results: V4 against V3

Same datasets, 2026-12-09. No false claims on any of them.

| Dataset | V3 | V4 |
| --- | --- | --- |
| v1Sparse random | 82.5% | **89.9%** |
| v1Sparse hamiltonian | 98.1% | 89.8% |
| FHCP (1001) | 0 | **8** |

- **The hamiltonian rows went down because V4 lost the generator's luck.** The plain DFS from 0 walks the planted cycle `0 → 1 → …` on any piece that isn't split; Warnsdorff doesn't follow labels. 89.8% is what branchShift really does on those graphs, and it matches the random rows.
- **On FHCP the line starts 5 to 13 times longer** and ends about twice as long:

| FHCP, no split | Graphs | Line at the start, V3 → V4 | Line at the end, V3 → V4 |
| --- | --- | --- | --- |
| ≤ 200 vertices | 24 | 26% → 50% | 78% → 89% |
| 201–1000 | 141 | 11% → 24% | 43% → 67% |
| 1001–3000 | 283 | 2% → 15% | 18% → 31% |
| > 3000 | 278 | 1% → 13% | 12% → 26% |

- **The 8 found are the dense FHCP graphs** (400 to 1123 vertices with about n²/4 edges): the Warnsdorff DFS alone walks a Hamiltonian path whose ends meet, with no moves.
- **35 FHCP graphs now get a complete line that doesn't close.** V3 had none. `closeWindow` closed none of them, after 544 rotations on average: the tail never comes next to the root, and the last 12 vertices of the line aren't enough to bring it there.
- **What stays off the line still doesn't touch it:** 93% `untouched`, 6% `no_path`, 1% `too_wide`, the same split as V3.

## Free lines: `V5`

`lib/solvers/hamiltonian/branchShift/v5.go`. Same Warnsdorff tree and cuts as V4; what changes is what happens after.

Every branch of the tree becomes a **line**: a plain path with no parent, so both ends are free. A `cover` keeps the lines and, for every vertex, its line (`owner`) and place on it (`pos`). Then the lines merge, in two stages:

**P stage** (`pStage`), in this order, starting over after every merge or rotation:

1. **The main line** (the longest) grows: `tryJoin` (an end touches another line's end), `tryTake` (a stretch of another line fits between two consecutive vertices, like `TryMove`), `tryExtend` (an end touches the middle of another line: it takes the longer side).
2. **The other lines** merge with each other: `tryJoin`, and `tryInsert` (a whole line fits between two consecutive vertices of another).
3. **Rotations** (`tryRotate`): a Pósa rotation at either end of a line, main first, to an end that line hasn't had since it last changed.

4. **Closing by rotations** (`closeByRotations`), when the P stage stops with one line through every vertex whose ends don't touch. `tryRotate` walks greedily, one end at a time; this searches the whole tree of rotations: a breadth-first search over the tails that rotations reach with the head fixed (`tailRotations`), one line per distinct tail, and for each of them the same search at the head with that tail fixed. Any line whose ends touch is a cycle. Each search stops at `MAX_ROTATION_TAILS` = 64 tails, so it builds at most 64 × 64 lines of O(n) each. Uncapped it was O(n³Δ), and it took up to 30 s on FHCP graphs that end open.

It always stops: the longest line never shrinks; while it stays the same length the number of lines only goes down; and between changes each line has finitely many new ends to rotate to. No move breaks an edge with a degree-2 end.

**One exact try** (`solve`, with `windows`): when the P stage stops with one line through every vertex whose ends don't touch, `closeSeam` rewires the window around the seam. The window is the line's last `tn` and first `hn` vertices, with the line vertices just inside them as anchors. A path from one anchor to the other through the whole window (`hamiltonianPath`), plus the line between the anchors, is a cycle. Every split of every size up to `MAX_WINDOW` is tried, so it rewires the tail, the head, or both. It's at most about 55 searches of up to 12 vertices, once per piece.

The stats: `lines_after_p` (lines when the P stage stopped), `np_merges` (1 when `closeSeam` closed the line) and `np_tries` (the exact searches it ran).

One line through every vertex whose ends touch is a cycle (`closed`); one line whose ends don't touch is `open`; more than one is `stuck`.

How V5 got here, and the results of every stage: [BranchShiftExperiments.md](BranchShiftExperiments.md).

## Propagation: `V6`

`lib/solvers/hamiltonian/branchShift/v6.go`. V5 on the graph left after `propagate`, which runs before the tree is built, and again on every piece a split leaves. Aimed at sparse graphs: FHCP is almost all cubic, where a path end has 2 free edges and line merges rarely line up.

Every vertex of a Hamiltonian cycle uses exactly 2 of its edges, so until nothing changes:

- A vertex with 2 edges forces both.
- A vertex with 2 forced edges loses the others.
- Forced edges form chains; the edge between a chain's two ends goes, since it would close a cycle short of every vertex. This is what cascades on cubic graphs: every deletion leaves 2 vertices one edge closer to degree 2.

The rules run on a `forcing` state of plain slices (edge status, degrees, forced counts, chain ends and sizes) with a worklist: only the vertices a change touches are checked again.

Every edge deleted is one no Hamiltonian cycle uses, so the graph left has a cycle exactly when the original does. The forcing settles the answer on its own when it meets a contradiction (a vertex with fewer than 2 edges, one with 3 forced, or a forced cycle short of every vertex: stop `forced`, a real "no") or forces a cycle through every vertex (`closed`). A piece's dummy vertex has degree 2, so its edges are forced from the start.

## Simplified: `V8`

`lib/solvers/hamiltonian/branchShift/v8.go`. What the experiments ([BranchShiftExperiments.md](BranchShiftExperiments.md)) kept, and nothing else. It's V6 without `closeSeam`, so it's the only version with no exact search in it: every step runs in polynomial time.

1. **Propagation** (`propagate`): delete the edges no cycle can use; a contradiction is a real "no".
2. **Cuts** (`CutVertex`, `CutPair`): a cut vertex or a 2-vertex cut with 3 or more sides is a real "no"; a 2-vertex cut with 2 sides splits the graph, and each piece goes back to step 1.
3. **Warnsdorff tree** (`RunWarnsdorff`): its branches become the lines.
4. **P stage** (`pStage`): join, take, extend and insert lines, rotate their ends, and search both ends' rotations to close the last line (`closeByRotations`, capped at `MAX_ROTATION_TAILS`).

`true` always comes with a cycle; a "no" from steps 1 and 2 is a proof; any other `false` is a miss. V7 (edge probes) was dropped: see the experiments.

## Files

All paths are relative to `backend/`.

| File | What it holds |
| --- | --- |
| `lib/structures/dfs/dfsTree.go` | `DfsTree`, `RunDfs`, the moves (`TryMove`, `Hang`, `RotateTail`, `rotate`) and their helpers, `Splice`, `Line`, `CutVertex`, `CutPair`, `RunWarnsdorff` and `fewestFree` |
| `lib/structures/dfs/dfsTree_test.go` | Low values against hand-computed ones, cuts checked against the graph, each move and its refusals |
| `lib/solvers/hamiltonian/branchShift/v1.go` | The walk: `take`, `hangUnder`, `rotateToUnseen`, `lineTail`, `walk`, `run`, `V1` |
| `lib/solvers/hamiltonian/branchShift/v2.go` | Window repair: `MAX_WINDOW`, `repair`, `closeWindow`, `V2` |
| `lib/solvers/hamiltonian/branchShift/v3.go` | Splitting: `sides`, `piece`, `splitAt`, `V3` |
| `lib/solvers/hamiltonian/branchShift/v4.go` | `V4` |
| `lib/solvers/hamiltonian/branchShift/v5.go` | Free lines: `cover`, the P moves, `pStage`, `tailRotations`, `closeByRotations`, `closeSeam`, `solve`, `weave`, `V5` |
| `lib/solvers/hamiltonian/branchShift/v6.go` | `propagate`, the `forcing` state (worklist `run`, `force`, `remove`, `left`), `graphOf`, `V6` |
| `lib/solvers/hamiltonian/branchShift/v8.go` | `V8`, the simplified version |
| `lib/solvers/hamiltonian/branchShift/v6_test.go` | Forcing by hand (a forced cycle, a short forced cycle, a chain-end edge), and against brute force: same answer on the graph left as on the original |
| `lib/solvers/hamiltonian/branchShift/v5_test.go` | The cover stays valid through the P stage and through `solve` on random graphs; a whole-line insert, a head join, a seam close and a close only a head rotation finds, by hand |
| `lib/solvers/hamiltonian/branchShift/v3_test.go` | Against brute force: a cut with 3+ sides has no cycle, and with 2 sides the graph has a cycle exactly when both pieces do |
| `lib/solvers/hamiltonian/branchShift/v2_test.go` | `closeWindow` on a line it closes and on a graph with no cycle |
| `lib/solvers/hamiltonian/branchShift/NPSolver.go` | `hamiltonianPath`: exact backtracking search for a path through a given set of vertices, from one vertex to another (or to any vertex with `ANY_END`), on the tree's `Adj`. The window repair's exact solver |
| `lib/solvers/hamiltonian/branchShift/NPSolver_test.go` | Hand-made windows, errors, cancellation, and a check against `bruteForce` (a cycle exists exactly when a path from 0 ends next to 0) |
| `lib/solvers/hamiltonian/branchShift/stats.go` | `DebugV1` and the `BRANCH_SHIFT_STATS` line |
| `lib/solvers/hamiltonian/branchShift/dispatcher.go` | Versions `v1` to `v6` and `v8`, and their `debug_` twins |
| `lib/solvers/hamiltonian/branchShift/v1_test.go` | Known graphs, never claiming a cycle brute force doesn't find (on shuffled labels), cancellation, `DebugV1` against `V1`. Each runs on V1 to V6 and V8, and V2 must find every cycle V1 finds |
| `src/cmd/hamiltonian/hamiltonianBenchmark.go` | CLI entries `shift` (`branchShift`) and `shiftDebug` (`branchShiftDebug`) |

## How to benchmark it

From `backend/`:

```bash
make build cmd

# Compare against branch & prune and brute force on the seeded datasets
./bin/cmd -graphs 0 -graph-output ../docs/benchmark/v1Default.jsonl -csv-output benchmark/shift-v1Default.csv -solvers brute,branch,shift -timeout-on 10s
./bin/cmd -graphs 0 -graph-output ../docs/benchmark/v1Sparse.jsonl -csv-output benchmark/shift-v1Sparse.csv -solvers brute,branch,shift -timeout-on 10s

# Why it misses: one stats line per graph, in dataset order
BRANCH_SHIFT_STATS=1 ./bin/cmd -graphs 0 -graph-output ../docs/benchmark/v1Sparse.jsonl -csv-output benchmark/shiftDebug-v1Sparse.csv -solvers brute,shiftDebug 2>&1 >/dev/null | grep '^{' > benchmark/shift-stats-v1Sparse.jsonl

# Every version on the same datasets: V1, V2 (windows), V3 (windows + 2-vertex cuts)
./bin/cmd -graphs 0 -graph-output ../docs/benchmark/v1Sparse.jsonl -csv-output benchmark/shiftAll-v1Sparse.csv -solvers brute,branch,shift,shift2,shift3,shift4 -timeout-on 10s
BRANCH_SHIFT_STATS=1 ./bin/cmd -graphs 0 -graph-output ../docs/benchmark/v1Sparse.jsonl -csv-output benchmark/shift3Debug-v1Sparse.csv -solvers brute,shift3Debug 2>&1 >/dev/null | grep '^{' > benchmark/shift3-stats-v1Sparse.jsonl

# Community graphs
./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -solvers shift,shift2,shift3,shift4 -timeout-on 30s
```

`-solvers` names: `shift` and `shiftDebug` run `v1` and `debug_v1` (CSV `branchShift`, `branchShiftDebug`); `shift2` and `shift2Debug` run `v2` and `debug_v2` (CSV `branchShiftV2`, `branchShiftV2Debug`); `shift3` and `shift3Debug` run `v3` and `debug_v3` (CSV `branchShiftV3`, `branchShiftV3Debug`); `shift4` and `shift4Debug` run `v4` and `debug_v4` (CSV `branchShiftV4`, `branchShiftV4Debug`); `shift5` and `shift5Debug` run `v5` and `debug_v5` (CSV `branchShiftV5`, `branchShiftV5Debug`); `shift6` and `shift6Debug` run `v6` and `debug_v6` (CSV `branchShiftV6`, `branchShiftV6Debug`); `shift8` and `shift8Debug` run `v8` and `debug_v8` (CSV `branchShiftV8`, `branchShiftV8Debug`).

Each stats line has `stop` (`closed`, `stuck`, `disconnected`, `cut`, `tough` or `error`), `line_len` (equal to `vertices` means the line was complete and only the closing failed), and counts of passes, takes, hangs, rotations, repairs, closes and splits (repairs and closes are 0 on V1, splits only on V3; after a split, the counts add up over the pieces, and `stop` and `line_len` are the last piece's). `start_len` is the line of the fresh DFS, before any move. On V2 and V3, `untouched`, `too_wide` and `no_path` sort the vertices off the line at the last repair call: no neighbour on the line, line neighbours more than `MAX_WINDOW` apart, or windows searched with no path. The lines carry no graph id: match them to the CSV by position (`row_number() over () - 1` with `set threads=1` in duckdb).

Two things to keep in mind when reading the results:

- **The `hamiltonian` rows say nothing about branchShift.** The generator plants the cycle `0 → 1 → … → n-1` and bitmaps list neighbours in ascending order, so the DFS from 0 walks the planted cycle and closes it with no moves. Judge it on the `random` rows, or on shuffled labels.
- **Graphs with as many edges as vertices are a single cycle,** so any solver finds them.

## Results: v1

Root 0, `docs/benchmark` datasets, analyzed with duckdb.

| Dataset | Graphs | branchPruner found | branchShift found | Median time (branchPruner / branchShift / brute force) | Slowest run (same order) |
| --- | --- | --- | --- | --- | --- |
| v1Default | random | 100% | 92.4% | 9.7 / 3.7 / 0.5 µs | 7.6 ms / 79 µs / 563 µs |
| v1Sparse | random | 100% | 78.4% | 11.3 / 5.7 / 1.5 µs | 31 ms / 87 µs / 461 ms |

Leaving out the graphs that are a single cycle, branchShift finds about **89%** of the cycles in v1Default and **50%** in v1Sparse. It never claimed a cycle that doesn't exist. Misses gather between 1.2 and 2.0 edges per vertex, the same weak spot the BFS version had; above about 2.6 there are none.

Why it misses, from the v1Sparse stats (149 missed cycles):

| The line when the walk stopped | Misses | Share |
| --- | --- | --- |
| Complete, but its tail never touched the root | 36 | 24% |
| 1 vertex short | 52 | 35% |
| 2 vertices short | 24 | 16% |
| 3–18 vertices short | 37 | 25% |

So **three misses out of four are a line that never covered everything**, usually by one or two vertices. Those vertices' neighbours sit far apart on the line, none of them can become the tail, and the head never moves: it's pinned to the root.

## Results: v1, v2 and v3

Root 0, `docs/benchmark` datasets and the 1001 FHCP graphs, 2026-12-08, analyzed with duckdb. Found = share of the graphs brute force says have a cycle; "no single cycle" leaves out the graphs with as many edges as vertices. Median times are over every graph, Hamiltonian or not.

| Dataset | Graphs | branchPruner | V1 | V2 (windows) | V3 (windows + 2-cuts) |
| --- | --- | --- | --- | --- | --- |
| v1Default | random | 100% | 92.4% (88.6%) | 98.9% (98.4%) | **99.4% (99.1%)** |
| v1Sparse | random | 100% | 78.4% (50.3%) | 81.6% (57.7%) | **82.5% (59.7%)** |
| v1Sparse | hamiltonian | 100% | 100% | 100% | 98.1% (96.8%) |
| FHCP | 1001, all Hamiltonian | 230 of 277 (fhcp-v9) | 0 | 0 | 0 |

In parentheses: found without the graphs that are a single cycle.

| Median / slowest run | branchPruner | V1 | V2 | V3 |
| --- | --- | --- | --- | --- |
| v1Default random | 14.7 µs / 9.2 ms | 5.4 µs / 0.8 ms | 5.1 µs / 1.5 ms | 14.2 µs / 1.3 ms |
| v1Sparse random | 17.7 µs / 30 ms | 8.2 µs / 0.6 ms | 11.1 µs / 1.1 ms | 62.4 µs / 1.3 ms |
| FHCP (all 1001) | — | 2.5 ms / 1.5 s | 4.1 ms / 2.6 s | 5.9 ms / 1.6 s |

What the numbers say:

- **No version claimed a cycle that doesn't exist,** on any dataset.
- **The windows fixed v1Default:** from 92.4% to 99.4%, close to branchPruner, and still faster and with a far lower worst case.
- **On v1Sparse they barely help:** 149 misses (V1) down to 121 (V3). Sparse lines miss vertices whose neighbours sit more than a window apart.
- **V3's hamiltonian rows are the honest ones.** V1 and V2 close the planted cycle `0 → 1 → …` because the DFS walks it (see "How to benchmark it"). V3's pieces get new labels, so it loses that luck: 98.1% is what branchShift really does on those graphs.
- **V3 proved "no" on 58 of the 282 v1Sparse graphs with no cycle** (20%), all through 2-vertex cuts with 3 or more sides. It never said `tough` on a graph with a cycle.
- **Splitting is where V3 wins:** on v1Sparse random graphs, V3 found 92% of those it split (493 of 535) and 49% of those it couldn't (77 of 156). The graphs with no 2-vertex cut are the hard ones.
- **FHCP: nothing, from any version.** See [Why FHCP gets nothing](#why-fhcp-gets-nothing) below.

Why V3 still misses on v1Sparse (121 missed cycles on random graphs, from the stats; after a split the line is the last piece's):

| The line when the walk stopped | Misses |
| --- | --- |
| Complete, but its tail never touched the root | 21 |
| 1–2 vertices short | 64 |
| 3 or more vertices short | 36 |

### Why FHCP gets nothing

From `shift3Debug` with `BRANCH_SHIFT_STATS=1` on all 1001 graphs (66 to 9528 vertices). Every run stopped as `stuck`; none said `tough`, which is right, since every FHCP graph has a cycle.

- **403 graphs split** at 2-vertex cuts (7 splits each on average), but some piece always got stuck. The other 598 have no usable 2-vertex cut.
- **The line stays short, and shorter the bigger the graph.** For the 598 that didn't split (`line_len` is only meaningful there):

| Vertices | Graphs | Line covers | Median vertices left off | Repairs (all graphs) | Closes |
| --- | --- | --- | --- | --- | --- |
| ≤ 200 | 24 | 78% | 14 | 1 | 0 |
| 201–1000 | 139 | 43% | 305 | 28 | 0 |
| 1001–3000 | 241 | 19% | 1655 | 79 | 0 |
| > 3000 | 194 | 15% | 3368 | 68 | 0 |

- **The windows almost never act:** 176 repairs over 598 graphs, and no closes, because no line ever got complete. A vertex off the line is only tried when its neighbours on the line sit within `MAX_WINDOW` of each other; on a line of hundreds of vertices in a cubic graph, they almost never do.
- **The DFS line starts tiny, and the walk can't make up for it.** Median over the 598 unsplit graphs (2105 vertices): the fresh DFS line holds 31 vertices (`start_len`), and the walk grows it to 184. On graphs over 1000 vertices the DFS line is 1–2% of the graph.
- **Almost nothing left off the line even touches it.** When the last repair gives up, the vertices off the line split into:

| | Share of the vertices off the line |
| --- | --- |
| `untouched`: no neighbour on the line | 93% |
| `no_path`: windows searched, no path | 6% |
| `too_wide`: line neighbours more than `MAX_WINDOW` apart | 1% |

  Wider windows would reach about 1%. The line is a thin path through a large graph, and what's off it sits behind the few vertices that do touch it.
- **In a cubic graph every inner line vertex has one free edge.** A take needs two consecutive line vertices whose free edges land on the two ends of one stretch, and a window needs a path that leaves the line and comes back through those single edges, so the line mostly grows at the tail (hangs), where there are two free edges.
- **So the wall is the walk, not the closing:** take, hang and rotation stall with most of the graph off the line, hundreds of rotations in. branchPruner got 230 of 277 through its extension and its search over move sequences, which branchShift doesn't have.

## Where we stand

**Done**, in the order built:

1. **Cut vertex:** `CutVertex()` before the walk, in every version. A real "no".
2. **The line as an array:** `Line()`, with `pos` for "where on the line is `v`".
3. **Exact path search:** `hamiltonianPath` in `NPSolver.go`, its own backtracking on `Adj`, restricted to a window.
4. **Splice:** `Splice(path)` puts a whole path on the line at once.
5. **Window repair (V2):** a vertex off the line is placed through an exact search on the line stretch between its neighbours.
6. **Closing window (V2):** a complete line's last stretch is rewired to end next to the root.
7. **2-vertex cuts (V3):** `CutPair()` splits the graph into pieces solved on their own; a cut with 3 or more sides is a real "no".
8. **Warnsdorff DFS (V4):** `RunWarnsdorff` builds the tree so the line starts long. See [Warnsdorff DFS](#warnsdorff-dfs-v4).
9. **Free lines (V5):** the tree's branches become paths with both ends free, merged by P moves and closed by rotations; one exact try at the seam.
10. **Propagation (V6):** forced and deleted edges before everything else, and a real "no" on a contradiction.
11. **Simplified (V8):** propagation, cuts and free lines, all polynomial.

Each step, what it tried to fix and what it measured: [BranchShiftExperiments.md](BranchShiftExperiments.md).

**What it can do (V6 and V8):**

- Find almost every cycle on the generated datasets: on v1Sparse, 99.3% of random and 99.6% of planted cycles (V6).
- Prove "no" on almost every generated graph without one: 272 of v1Sparse's 282, through cuts and forcing.
- Never claim a cycle that isn't there.

**What it can't:**

- **FHCP.** 15 of 1001 (V6). Most of them are cubic, where no vertex starts with 2 edges, so the forcing has nothing to start from; and with 3 edges per vertex, line merges rarely line up.
- **Prove "no" on 3-connected graphs** with no forced edges, like Petersen: that still needs an exhaustive search.

**Can't ever, cheaply:** guarantee one line through every vertex. That's a Hamiltonian path, which is NP-complete like the cycle. What can be guaranteed is that the exponential part stays small.

## Next

The experiments spent their effort on making fewer exact calls. The other half is making each one cheaper; see [What's next](BranchShiftExperiments.md#whats-next) in the experiments.
