# Branching Solver: algorithms and heuristics

Every technique [Branching Solver](BranchingSolver.md) uses, under its standard name: what it does here, what it costs, and what measuring it showed. How it was built, and every technique that was tried and removed, is in [the change log](../changeLog.md).

## What kind of algorithm it is

The Hamiltonian cycle problem is NP-complete, so no known algorithm decides it in polynomial time. The solver gives up completeness instead of polynomial time:

- **Everything it runs is polynomial,** except two exact searches whose size is capped by a constant (windows of at most 20 vertices).
- **Its answers never lie.** `Found` comes with a cycle that the tests check edge by edge, and `ProvenNone` comes from a real proof. When neither applies, the answer is `NotFound`, which says nothing about the graph.
- **It is reproducible.** Its only randomness is the order of the restart roots, drawn from a generator with a fixed seed, so the same graph and seed always give the same run.

In one sentence: it keeps a **path cover** of the graph and grows one main path through it by **Pósa rotation–extension** and **segment insertion**, closes it with a **breadth-first search over its Pósa rotations**, repairs that path with **exact search on bounded windows**, and **restarts** from other roots when it gets stuck, after **forced-edge propagation** has reduced the graph.

| Technique | Standard name | File | Kind |
| --- | --- | --- | --- |
| Degree-2 forcing, short-cycle removal | Forced-edge propagation (Rubin's rules) | `reductions/core/propagate.go`, `forcing.go` | Exact reduction |
| Starting line and pieces | BFS tree + long-path decomposition | `pathCover/core/bfsLine.go`, `bfsChains.go` | Construction |
| Line + pieces | Path cover | `pathCover/core/state.go` | Representation |
| `extend` | Pósa extension | `pathCover/core/extend.go` | Improvement move |
| `rotate` | Pósa rotation | `pathCover/core/rotate.go` | Improvement move |
| `closeRotations` | Pósa rotation closure, searched breadth first | `pathCover/core/closeRotations.go` | Polynomial search, O(n³) |
| `take` | Segment insertion (Or-opt-like) | `pathCover/core/take.go` | Improvement move |
| `window`, `closeWindow` | Exact local re-optimization (large neighbourhood search) | `windows/core/window.go`, `closeWindow.go` | Bounded exact search |
| Window search ≤ 12 vertices | Backtracking with degree pruning | `windows/core/pathDfs.go` | Exact, 2^O(k) |
| Window search 13–20 vertices | Bellman–Held–Karp dynamic programming | `windows/core/heldKarp.go` | Exact, O(2^k·k) |
| Restarts | Multi-start local search | `pathCover/core/state.go` (`Restart`) | Diversification |

## Representation

- **Bitset adjacency** (`pathCover/core/bitset.go`). One bitset per vertex: edge test O(1), memory n²/8 bytes per matrix. Two matrices: `Adj` (usable edges) and `Forced` (edges every cycle must use). 1 MB at n = 2,000, 25 MB at n = 10,000.
- **Path cover.** The line and the pieces are vertex-disjoint paths that together cover every vertex; the solver's whole job is to merge them into one path whose ends touch. `PieceOf` and `Pos` give each vertex's path and index in O(1), so every move costs O(m) or less. Nothing else is stored: depths, lowpoints and BFS trees are computed when a stage needs them and dropped afterwards.

**Discovered:** the two solvers before this one stored derived fields (depths, labels, lowpoints) in their trees, and most of their cost and bugs came from keeping those fields up to date after every move (see [the change log](../changeLog.md)). Storing only what can't be recomputed removed that class of bug entirely.

## Reductions (exact, before anything is built)

### Forced-edge propagation

Rules every Hamiltonian cycle obeys, applied with a work queue until nothing changes (Rubin 1974 used the same rules in his exact search):

1. A vertex with 2 edges uses both: they become forced.
2. A vertex with 2 forced edges uses no other: the rest are removed.
3. An edge between the two ends of a forced path that misses some vertex would close a cycle too short: it is removed.

Contradictions prove "no": a vertex left with fewer than 2 edges, one with 3 forced edges, or a short forced cycle. Forced edges through every vertex are the cycle itself. Each call rebuilds its bookkeeping (degrees, path ends, sizes) from the matrices, about O(n²/64 + n + m).

**Measured:**

- **Graphs without a cycle:** the reductions prove "no" on most of them in microseconds (median 2.9 µs on default, 6.8 µs on sparse).
- **FHCP:** the reductions took 22 → 33 found. Removing edges leaves the later moves fewer wrong options.
- **All 450 "no" proofs** on default, sparse and FHCP ≤ 2000 came from propagation; the cut-vertex and 2-vertex-cut tests and the split at 2-vertex cuts added nothing and were removed.

## Construction: the starting path cover

`bfsLine`: a BFS tree from the root. The line is the longest path through the root in that tree, its deepest branch plus its second deepest. Every other vertex goes into a chain that follows deepest sons from where it leaves its parent's path. This is the long-path decomposition of the tree (Bender and Farach-Colton 2004), so the pieces are as long as the tree allows. The root is the highest-degree vertex.

**Measured:** this is what made the solver work on large graphs at all. FHCP went from 0 to 22 found, because long pieces give `take` something to work with. It also exposed a test bias: the generator's planted cycle is always 0 → 1 → … → n−1, and ties broken by lowest label had been following it by luck. The BFS order removed that luck, and planted-graph scores dropped until windows brought them back.

**BFS against DFS** (`branching-dfs`, FHCP ≤ 2000, where both runs finished): the run finds 21 graphs against 138, and 0 of 53 cubic ones against 34. Its misses come close (the best line holds 98.4% of the vertices at the median, 10 left off), but only 83 of 338 runs ever had a complete line, against 246 with BFS. A DFS tree follows parent links, not levels, so the vertices it leaves off sit far apart on the line from their neighbours, and `take` can't place them between two consecutive line vertices: it needs 5× the `take` calls and 4× the rotations. A BFS tree keeps every edge between the same or consecutive levels, so a piece's neighbours on the line sit close together.

## Improvement moves (polynomial)

The build runs these in order of cost. After any one makes progress, it starts again from the cheapest.

- **`extend`, Pósa extension.** An end of the line touches a piece: append that piece's longest stretch from the touched vertex. O(deg).
- **`take`, segment insertion.** Consecutive line vertices L[i] and L[i+1] both touch the same piece: insert the stretch of that piece between them, the longest such stretch over the whole line. This is the insertion step of TSP insertion heuristics (Rosenkrantz, Stearns and Lewis 1977) and of Or-opt (Or 1976), applied to a stretch. For one vertex it is the "absorption" step of the absorbing method (Rödl, Ruciński and Szemerédi 2006). One map of index ranges per gap makes a pass O(m). The first version was O(n²).
- **`rotate`, Pósa rotation** (Pósa 1976). The tail touches L[i]: reverse L[i+1 .. end], and L[i+1] becomes the new tail, with the same vertices on the line. It prefers new ends that touch a piece, or the other end when the line is complete, and never returns to an end already seen at the current line length. That rule (tabu-like) is what makes it stop: at most n rotations per length.

- **`closeRotations`, the rotation closure.** For a line that holds every vertex but whose ends don't touch, once `rotate` has run out. Every line that rotations at either end reach is visited breadth first, one per pair of ends (an n² bitset marks the pairs seen), until one has touching ends. This is the set of ends Pósa's lemma (Pósa 1976) reasons about, searched in full instead of followed along one path: at most n²/2 lines, each O(n) to build and scan, so O(n³). The project's first solver, branch & prune, had the same search (`closeLine`) and that is where most of its FHCP wins came from.

**Measured:**

- **`closeRotations`:** FHCP ≤ 2000 141 → 240 found, the same order of gain as restarts. Degrees 3–4: 91 → 179; cubic: 39 → 50. Before it, every one of the 101 cubic and degree 3–4 misses had a line through every vertex that `rotate` and `closeWindow` couldn't close; after it, none is given up on (the 5 not found run out of time). It closes 205 of the 240.
  - Rotating only one end, then only the other (Pósa's two levels), found 147: the closings need rotations at both ends in any order.
  - Capping the search at 4·n lines, so the solver restarts sooner, found 148: the closings lie deep in the search, and other roots don't replace that.
  - The price is time on large graphs: up to about 20 s for one search near 2,000 vertices.
- **Against a plain Pósa solver** (random extension and rotation, the `posa` baseline): choosing which end and which stretch to use already beats it (97.9% against 94.7% on default random graphs, step 2).
- **`take`:** adds about a point on small graphs. It matters on large graphs only once the BFS starting line gives it long pieces.
- **Path merging** (joining two pieces whose ends touch) was removed: it locked pieces together before `extend` and `take` could place them better, and without it FHCP ≤ 2000 found 6 more graphs in 20% less time.

## Exact search on bounded windows

When the cheap moves are stuck, a small part of the problem is solved exactly. This is large neighbourhood search (Shaw 1998): destroy a bounded part of the solution and rebuild it optimally.

- **`window`:** for each piece, a window made of the piece, the line stretch around where it attaches, and other pieces touching that stretch. The exact search looks for a path through all of it that keeps the stretch's two inner ends, and the path replaces the stretch. Each piece gets one window of ≤ 20 vertices.
- **`closeWindow`:** the line holds every vertex but its ends don't touch. The window is the line's first and last stretches, searched for a path that closes the cycle. A line of ≤ 20 vertices is searched whole, so on small graphs this is an exact cycle search.

The exact searches, on a window of k vertices with one bitmask word per vertex:

- **k ≤ 12: backtracking** that cuts a branch as soon as an unvisited vertex has fewer than 2 ways in and out left (1 if it may end the path).
- **k = 13–20: Bellman–Held–Karp** dynamic programming over subsets (Bellman 1962; Held and Karp 1962). `reach[mask]` is a bitmask of every vertex a path from the start over exactly `mask` can end at, so one word per subset holds all the path ends: O(2^k · k) time, 2^k words (4 MB at k = 20).
- **Pieces as forced chains:** an inner piece vertex may only step to its two piece neighbours, which prunes most paths. A second search that let pieces break apart never found a path the first missed, and was removed.

Three things make windows affordable:

1. **A failed window is remembered** (`State.FailedWindows`). The build never changes `Adj`, so the same window (same vertices, ends and piece structure) would fail again. On a long line, every piece before the one that fits used to be searched again on every call.
2. **Fail fast:** a window where some vertex already lacks the edges a path needs is turned down before any search.
3. **Held–Karp tables are reused** (`sync.Pool`) instead of allocated per search.

**Measured:**

- **Accuracy:** windows made the seeded sets nearly exact (100% on default, 99.7–100% on sparse) and took FHCP from 33 to 40 found.
- **Cost:** they also made FHCP 4× slower (12.9 → 55.9 s). The three cost fixes brought that to 20.4 s and changed no answer.

## Restarts and the choice of root

When the build is stuck, the line and pieces are cleared and the build starts again from another root, up to `restarts` times (100 by default). The reduced graph and the failed-window memo carry over. This is multi-start local search.

**Measured:** the biggest gain of the whole project.

| FHCP ≤ 2000 | Graphs | One root (step 7) | Restarts (step 9) |
| --- | --- | --- | --- |
| Cubic | 53 | 0 | 34 |
| Degrees 3–4 | 181 | 29 | 94 |
| Dense | 11 | 11 | 11 |
| Hubs and other | 93 | 0 | 0 |
| **All** | **338** | **40** | **139** |

The seeded sets also reached 100% of their Hamiltonian graphs. The whole FHCP ≤ 2000 run took 20.6 minutes. 1,000 restarts instead of 100 lost nothing and found 18 more graphs (median 1.2 s each), but every miss then runs to the timeout, so the count stayed at 100.

Once `closeRotations` closes complete lines, restarts matter less: 164 of the 240 graphs it finds close on the first try, 58 need 1–9 restarts and 18 need 10–53.

**Which roots, and why it matters:**

| Root order | Step | Found, on the same graphs | Note |
| --- | --- | --- | --- |
| One root only (highest degree) | 7 | 40 of 338 | |
| Pseudo-random, PCG with a fixed seed | 9 | 139 of 338 | Deterministic: same roots every run |
| Best-ranked by the starting line (fewest pieces, then longest line) | 11 | 65 against step 9's 74, on 171 graphs | Worse |
| Farthest-first traversal (Gonzalez 1985) | 12 | 126 of 338 | Worse; 149 found by step 9 or 12 together |

**What this shows:**

- **The root decides most of the outcome.** Of the 99 graphs restarts added, the median one needed about 20 tries, and 30 needed more than 50 (estimated as step 9's time divided by step 7's, the cost of one try). A root that works is rare.
- **A spread of roots beats a "best" root.** Ranking roots by how good their starting line looks put the tries in one region of the graph: neighbouring vertices build nearly the same BFS tree, so they score alike, and the tries were variations of one start.
- **Spread by distance is not enough either.** Farthest-first spreads the tries out in distance, but on gadget-built graphs the farthest vertices tend to be the same kind of vertex. A pseudo-random sequence picks each kind in proportion to how common it is. Farthest-first lost most on cubic graphs (34 → 25).
- **Which graphs close depends on the order.** Steps 9 and 12 found different sets: 149 graphs between them, against 139 and 126 alone.

## Main findings

1. **Which root the line starts from matters as much as any single move.** Restarts from other roots raised FHCP ≤ 2000 from 40 to 139 found; only the full rotation search added as much (141 → 240).
2. **Variety in the starting roots matters more than how good each start looks.** Ranking roots by their starting line, or spreading them by distance, both did worse than a seeded pseudo-random order.
3. **Long starting pieces are what make insertion work** (BFS long-path decomposition: FHCP 0 → 22), and they have to sit next to their neighbours on the line: starting from a DFS tree instead finds 21 graphs where BFS finds 138.
4. **Exact reductions are cheap and prove most "no" answers** in microseconds; they also helped FHCP (22 → 33).
5. **Exact search on small windows makes small graphs nearly exact,** at a cost that has to be managed: remembering failed windows made the solver 3× faster with no answer changed.
6. **Local techniques reach a wall on the sparse hub graphs,** 529 of the 1,001: a cubic mesh plus k hubs, where the cycle must split the mesh into exactly k hub-to-hub paths. Neither restarts nor building without the hubs first found any; only forced-edge backtracking did, and its exponential cost was not accepted (see [the change log](../changeLog.md)).
7. **The techniques work in combination, not alone.** On FHCP ≤ 2000 in the final run, each technique's solver alone finds 0 (windows), 1 (Pósa), 11 (reductions), 20 (path cover) or 127 (path cover with restarts), 139 between them; together they find 239, 102 of which no part finds alone.
8. **Closing a complete line needs a full search, not a walk.** A line through every vertex was there on every cubic and degree 3–4 miss; following one path of rotations rarely closed it, searching all of them breadth first did (FHCP ≤ 2000 141 → 240).
9. **Over 2000 vertices the solver hits both walls at once.** It finds 35 of the 663 FHCP graphs that size. The 495 hub graphs fail by structure: 321 use all 100 restarts in seconds, with a best line of about 40% of the vertices at the median and never a complete one. The 168 cubic and degree 3–4 graphs fail by cost: every miss built a complete line on its first try and ran out of time closing it, since the full rotation search is O(n³). Path cover with restarts, cheaper per try, finds 44 of them (see [Results](BranchingSolver.md#large-graphs-over-2000-vertices)).
10. **The answers never lie.** Across every step and dataset, no run claimed a cycle that isn't there or proved "no" on a graph that has one.

## Complexity

n vertices, m edges, Δ the largest degree, w = 64 bits per word, P the number of pieces (P < n), R = `restarts`, and C = 2^20 · 20 ≈ 2·10^7, the steps of one Held–Karp search on the largest window. Going through a vertex's neighbours in its bitset costs O(n/w + deg).

### Each stage

| Group | Stage | One call | Calls |
| --- | --- | --- | --- |
| Reductions | `propagate` | O((n + m) · (n/w + Δ)): a vertex is queued again only when one of its edges is forced or removed, which happens at most once per edge | Once per run |
| Path cover | `bfsLine` | O(n²/w + m), one BFS over the bitsets | Once per try |
| | `extend` | O(n/w + Δ): the neighbours of the two ends | Each success adds a vertex: at most n |
| | `take` | O(n²/w + m): the neighbours of every line vertex | Each success adds a vertex: at most n |
| Pósa rotations | `rotate` | O(n/w + Δ + n): the end's neighbours, then reversing a stretch | At most n per line length, so n² per try |
| | `closeRotations` | O(n³): at most n²/2 lines, each O(n) to copy and O(n) to scan; O(n²/w) memory for the pairs seen, plus its queue | At most once per try: it closes the cycle, or no stage can move the line and the try ends |
| Windows | `window` | Up to P window searches, each at most C, plus building them: O(P · (C + n/w)) | Each success adds a vertex: at most n |
| | `closeWindow` | One search of at most C | Only on a complete line: at most n, one per rotation at full length |

A failed window is never searched again (`FailedWindows`), so in practice most window calls cost far less than C.

### How the parts add up

```
T = T_propagate + (R + 1) · T_try
```

`propagate` is outside the restarts: the reduced graph carries over to every try. A try is `bfsLine` once and then **passes**: a pass runs the stages from the cheapest and starts over after the first one that makes progress. So a stage's cost is not paid once per success of its own, but once per pass that reaches it:

- **Number of passes:** at most one per success, that is n (growth) + n² (rotations) + 1 (the closing), so O(n²).
- **`extend` and `take`** run on every pass: O(n²) · O(n²/w + m).
- **`rotate`:** O(n²) rotations of O(n) each: O(n³).
- **`closeRotations`:** O(n³), once.
- **`window`** runs only on passes where `rotate` ran out, at most once per line length: O(n) · O(P · C). **`closeWindow`:** O(n · C).

```
T_try = O(n² · (n²/w + m))   path cover, re-run on every pass
      + O(n³)                Pósa rotations: rotate and closeRotations
      + O(n · P · C)         windows
```

On sparse graphs (m = O(n), as in FHCP) that is O(n⁴/w + n² · C) per try, and the whole run is O(n² · (n/w + Δ)) + (R + 1) · T_try. Every term is polynomial; C is a constant, large because the windows are exact.

### Bound and practice

These are worst cases. The stats (`BRANCHING_STATS`) count every success per stage, which is the number of passes a try actually made: on FHCP ≤ 2000 a try makes thousands of passes, not the n² the bound allows (for example, 9 rotations on a 1,990-vertex graph found on its first try). The measured time per try (about 19 ms at the median of the misses, total time / 101 tries) and how it grows with n show how far below the bound the real runs are.

The O(n³) of `closeRotations` is the one term that does reach the time limit. On FHCP graphs over 2000 vertices, every cubic and degree 3–4 miss timed out on its first try with a complete line: at n = 3,000, n³ is about 2.7·10¹⁰ steps, and one try no longer fits in 30 s.

### The other solvers

| Solver | Time | Memory | Exact |
| --- | --- | --- | --- |
| `bruteForce` v2 | O(n!) worst case: backtracking over paths from a fixed vertex, with pruning | O(n²/w) | Yes |
| `heldKarp` | O(2^n · n), one word of path ends per subset | O(2^n) words; at most 28 vertices | Yes |
| `posa` (baseline) | At most 10 · n² random steps of O(n): O(n³) | O(n²/w) | No |
| `reductions` | `propagate` alone | O(n²/w) | Proves "no" only |
| `pathcover`, `pathcover-restarts` | The path cover and `rotate`, without `closeRotations`: (R + 1) · (O(n² · (n²/w + m)) + O(n³)) | O(n²/w) | No |
| `windows` | `bfsLine`, then the windows: O(n · P · C) | O(n²/w) + 4 MB | No |
| `branchingSolver` | All of the above, as derived here | O(n²/w) + the rotation search | No |

## References

- Bellman, R. (1962). Dynamic programming treatment of the travelling salesman problem. *Journal of the ACM*, 9(1).
- Bender, M. A., Farach-Colton, M. (2004). The level ancestor problem simplified. *Theoretical Computer Science*, 321(1).
- Gonzalez, T. F. (1985). Clustering to minimize the maximum intercluster distance. *Theoretical Computer Science*, 38.
- Haythorpe, M. (2019). FHCP Challenge Set: the first set of structurally difficult instances of the Hamiltonian cycle problem. *Bulletin of the ICA*.
- Held, M., Karp, R. M. (1962). A dynamic programming approach to sequencing problems. *Journal of SIAM*, 10(1).
- Or, I. (1976). *Traveling salesman-type combinatorial problems and their relation to the logistics of regional blood banking.* PhD thesis, Northwestern University.
- Pósa, L. (1976). Hamiltonian circuits in random graphs. *Discrete Mathematics*, 14(4).
- Rödl, V., Ruciński, A., Szemerédi, E. (2006). A Dirac-type theorem for 3-uniform hypergraphs. *Combinatorics, Probability and Computing*, 15(1–2).
- Rosenkrantz, D. J., Stearns, R. E., Lewis, P. M. (1977). An analysis of several heuristics for the traveling salesman problem. *SIAM Journal on Computing*, 6(3).
- Rubin, F. (1974). A search procedure for Hamilton paths and circuits. *Journal of the ACM*, 21(4).
- Shaw, P. (1998). Using constraint programming and local search methods to solve vehicle routing problems. *CP 1998*, LNCS 1520.
