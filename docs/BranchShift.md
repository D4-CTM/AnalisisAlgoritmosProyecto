# Branch Shift

A Hamiltonian cycle solver that goes back to the core of [branch & prune](BranchPruneIdea.md), built on a DFS tree instead of a BFS tree. It grows **one line** from the root by shifting stretches of other branches into it, and closes it when its tail touches the root. It's a heuristic: `true` is always a real cycle, `false` means "not found". Background (Dirac, Pósa rotations, cuts): [HamiltonianCycle.md](HamiltonianCycle.md).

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

The fields marked "No" are a **snapshot of the fresh DFS**. Only the cut search reads them, and it runs before any move; a piece that needs them again gets a fresh DFS (O(n + m)) instead of a repair, so nothing cascades.

`Low1`/`Low2` are what make cuts cheap: for a son `r` of `b`, `{Order[Low1[r]], b}` is a 2-vertex cut when `Low1[r] < Num[b] ≤ Low2[r]` (the subtree reaches above `b`, but only one place). With `Low1[r] ≥ Num[b]`, `b` is a cut vertex and there is no cycle.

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

### Forced edges

`IsForceEdge(v)` is true when `v` has degree 2: a cycle must use both of its edges. Take and rotate leave an edge alone when either end has degree 2.

## The walk: `V1`

`lib/solvers/hamiltonian/branchShift/v1.go`. The line starts at vertex 0, the DFS root.

```
DFS from 0 (disconnected → false)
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

## Files

All paths are relative to `backend/`.

| File | What it holds |
| --- | --- |
| `lib/structures/dfs/dfsTree.go` | `DfsTree`, `RunDfs`, the moves (`TryMove`, `Hang`, `RotateTail`, `rotate`) and their helpers |
| `lib/structures/dfs/dfsTree_test.go` | Low values against hand-computed ones, cuts checked against the graph, each move and its refusals |
| `lib/solvers/hamiltonian/branchShift/v1.go` | The walk: `take`, `hangUnder`, `rotateToUnseen`, `lineTail`, `walk`, `V1` |
| `lib/solvers/hamiltonian/branchShift/stats.go` | `DebugV1` and the `BRANCH_SHIFT_STATS` line |
| `lib/solvers/hamiltonian/branchShift/dispatcher.go` | Versions `v1` and `debug_v1` |
| `lib/solvers/hamiltonian/branchShift/v1_test.go` | Known graphs, never claiming a cycle brute force doesn't find (on shuffled labels), cancellation, `DebugV1` against `V1` |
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

# Community graphs
./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp -solvers shift -timeout-on 30s
```

Each stats line has `stop` (`closed`, `stuck`, `disconnected` or `error`), `line_len` (equal to `vertices` means the line was complete and only the closing failed), and counts of passes, takes, hangs and rotations. The lines carry no graph id: match them to the CSV by position (`row_number() over () - 1` with `set threads=1` in duckdb).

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

## What it can and can't solve

- **Can:** grow a line through most of the graph in microseconds, with bounded work and no false cycles. When the line covers everything and rotations bring the tail next to the root, it closes the cycle.
- **Can't, yet:**
  - **Prove "no".** `false` is "not found" (except on disconnected graphs).
  - **Fix lines that need two edges changed at once.** No single take, hang or rotation does that.
  - **Reach vertices whose neighbours sit far apart on the line,** or that only the head could reach.
- **Can't ever, cheaply:** guarantee one line through every vertex. That's a Hamiltonian path, which is NP-complete like the cycle. What can be guaranteed is that the exponential part stays small.

## Next

In order, one part at a time:

1. **Exact window repair.** A piece the walk couldn't place touches the line at a few spots. The line stretch between its first and last contact (the window, with ends `u` and `v`), plus the piece, is a small problem: find a path from `u` to `v` through all of it.
   - Adding a dummy vertex `w` adjacent only to `u` and `v` turns that into a Hamiltonian cycle problem, which `bruteForce` or `heldKarp` solve as they are.
   - If a path is found, splice it into the line. If not, widen the window, up to a size cap.
   - When the window reaches an end of the line, `w` touches every vertex instead, so that side can end anywhere.
   - Answers stay right: only real paths are spliced in.
2. **Closing window.** The same for the 24% where the line is complete but its ends don't meet: solve the region around the head and the tail exactly.
3. **Line division.** With a complete line as an array of positions, `{line[i], line[j]}` cuts off the stretch between them when no edge from that stretch leaves it.
   - That side is already solved by the line, so only the other side is left.
   - Collapse the stretch into a dummy `w` and repeat. Each cut proves that part of the line is right, and shrinks what's left.
   - A cut with 3 or more sides proves there is no cycle.
4. **Cuts on the fresh tree.** The `Low1`/`Low2` test splits the graph into independent pieces before the walk: a cycle exists only if every piece has one. A cut vertex proves there's none. Each piece gets its own DFS and walk.
5. **What's left.** The 3-connected pieces that still don't close go to an exact solver, which is the only way to a real "no" on graphs like Petersen.
