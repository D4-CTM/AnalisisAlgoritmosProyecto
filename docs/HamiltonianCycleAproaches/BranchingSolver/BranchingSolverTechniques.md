# Branching Solver: algorithms and heuristics

Every technique [Branching Solver](BranchingSolver.md) uses, under its standard name: what it does here, what it costs, and what measuring it showed. How it was built, step by step, is in [the experiments log](BranchingSolverExperiments.md); this page is the summary of both, for explaining the solver.

## What kind of algorithm it is

The Hamiltonian cycle problem is NP-complete, so no known algorithm decides it in polynomial time. The solver gives up completeness instead of polynomial time:

- **Everything it runs is polynomial,** except two exact searches whose size is capped by a constant (windows of at most 20 vertices).
- **Its answers never lie.** `Found` comes with a cycle that the tests check edge by edge, and `ProvenNone` comes from a real proof. When neither applies, the answer is `NotFound`, which says nothing about the graph.
- **It is reproducible.** Its only randomness is the order of the restart roots, drawn from a generator with a fixed seed, so the same graph and seed always give the same run.

In one sentence: it keeps a **path cover** of the graph and grows one main path through it by **Pósa rotation–extension**, **segment insertion** and **path merging**, repairs that path with **exact search on bounded windows**, and **restarts** from other roots when it gets stuck, after **forced-edge propagation** and **2-cut decomposition** have reduced the graph.

| Technique | Standard name | File | Kind |
| --- | --- | --- | --- |
| Degree-2 forcing, short-cycle removal | Forced-edge propagation (Rubin's rules) | `reductions/core/propagate.go`, `forcing.go` | Exact reduction |
| Disconnected / cut vertex → "no" (removed) | Biconnectivity test (Hopcroft–Tarjan lowpoints) | removed, see git history | Exact proof |
| 2-vertex cuts (removed) | Separation pairs (type 1) | removed, see git history | Exact reduction and proof |
| Split and stitch (removed) | Decomposition at separation pairs | removed, see git history | Exact decomposition |
| Starting line and pieces | BFS tree + long-path decomposition | `pathCover/core/bfsLine.go`, `bfsChains.go` | Construction |
| Line + pieces | Path cover | `pathCover/core/state.go` | Representation |
| `extend` | Pósa extension | `pathCover/core/extend.go` | Improvement move |
| `rotate` | Pósa rotation | `pathCover/core/rotate.go` | Improvement move |
| `take` | Segment insertion (Or-opt-like) | `pathCover/core/take.go` | Improvement move |
| `give` (removed) | Path merging | removed, see git history | Improvement move |
| `window`, `closeWindow` | Exact local re-optimization (large neighbourhood search) | `windows/core/window.go`, `closeWindow.go` | Bounded exact search |
| Window search ≤ 12 vertices | Backtracking with degree pruning | `windows/core/pathDfs.go` | Exact, 2^O(k) |
| Window search 13–20 vertices | Bellman–Held–Karp dynamic programming | `windows/core/heldKarp.go` | Exact, O(2^k·k) |
| Restarts | Multi-start local search | `pathCover/core/state.go` (`Restart`) | Diversification |
| Hubs last (removed) | Two-phase construction: path cover of G − H, then insert H | removed, see git history | Construction order |

## Representation

- **Bitset adjacency** (`pathCover/core/bitset.go`). One bitset per vertex: edge test O(1), memory n²/8 bytes per matrix. Two matrices: `Adj` (usable edges) and `Forced` (edges every cycle must use). 1 MB at n = 2,000, 25 MB at n = 10,000.
- **Path cover.** The line and the pieces are vertex-disjoint paths that together cover every vertex; the solver's whole job is to merge them into one path whose ends touch. `PieceOf` and `Pos` give each vertex's path and index in O(1), so every move costs O(m) or less. Nothing else is stored: depths, lowpoints and BFS trees are computed when a stage needs them and dropped afterwards.

**Discovered:** the earlier solvers (branchPruner, branchShift) stored derived fields (depths, labels, lowpoints) in their trees, and most of their cost and bugs came from keeping those fields up to date after every move. Storing only what can't be recomputed removed that class of bug entirely.

## Reductions (exact, before anything is built)

### Forced-edge propagation

Rules every Hamiltonian cycle obeys, applied with a work queue until nothing changes (Rubin 1974 used the same rules in his exact search):

1. A vertex with 2 edges uses both: they become forced.
2. A vertex with 2 forced edges uses no other: the rest are removed.
3. An edge between the two ends of a forced path that misses some vertex would close a cycle too short: it is removed.

Contradictions prove "no": a vertex left with fewer than 2 edges, one with 3 forced edges, or a short forced cycle. Forced edges through every vertex are the cycle itself. Each call rebuilds its bookkeeping (degrees, path ends, sizes) from the matrices, about O(n²/64 + n + m).

### Cut vertex (removed)

A Hamiltonian cycle stays connected after removing any one vertex, so a disconnected graph or a cut vertex proves "no". One DFS with lowpoints (Hopcroft and Tarjan 1973).

### 2-vertex cuts (removed)

If removing {a, b} splits the graph, a Hamiltonian cycle passes a and b once each, so it crosses between at most two sides:

- **3 or more sides:** no cycle.
- **2 sides:** the cycle runs a → side → b → other side → a, so it never uses the edge a–b, which is removed. If a–b is forced, that's a contradiction.

Only type-1 separation pairs are searched (the pair cuts off a DFS subtree: it reaches above b at exactly one vertex a). Type-2 pairs (a stretch of a tree path) would need the full triconnected-components algorithm (Hopcroft and Tarjan 1973; SPQR trees). Missing some means missing reductions, never a wrong answer.

### Split and stitch (removed)

At the most balanced type-1 pair with at least 2 vertices on each side, each side becomes its own instance: the side, a and b, and a dummy vertex joined only to a and b. The dummy has degree 2, so any cycle in the child uses a–dummy–b, and the rest is an a → b path through the side. The graph has a Hamiltonian cycle exactly when both children do, and the two paths stitch into it. Each child runs the whole solver recursively.

**Early stop:** the smaller child goes first. If it is not found, no cycle can come through the split, so the bigger child only runs its reductions (a proof there still proves "no") and the graph falls back to its own build. A failed split then costs about what not splitting costs.

**Measured:**

- **Graphs without a cycle:** the reductions prove "no" on most of them in microseconds (median 2.9 µs on default, 6.8 µs on sparse).
- **FHCP:** the reductions alone took 22 → 33 found. Removing edges leaves the later moves fewer wrong options.
- **Split:** fired on many FHCP graphs but changed no answer. Before the early stop, it made 27 graphs 1.5× faster or more and 23 graphs 1.5× slower or more.
- **Removed after the stats** (`branching-debug` on default, sparse and FHCP ≤ 2000): all 450 "no" proofs came from propagation. The cut vertex test never fired, the 2-vertex cut test removed one edge on one graph that was found anyway, and the split proved nothing; it closed 411 small seeded graphs first, which the build is expected to close on its own.

## Construction: the starting path cover

`bfsLine`: a BFS tree from the root. The line is the longest path through the root in that tree, its deepest branch plus its second deepest. Every other vertex goes into a chain that follows deepest sons from where it leaves its parent's path. This is the long-path decomposition of the tree (Bender and Farach-Colton 2004), so the pieces are as long as the tree allows. The root is the highest-degree vertex.

**Measured:** this is what made the solver work on large graphs at all. FHCP went from 0 to 22 found, because long pieces give `take` and `give` something to work with. It also exposed a test bias: the generator's planted cycle is always 0 → 1 → … → n−1, and ties broken by lowest label had been following it by luck. The BFS order removed that luck, and planted-graph scores dropped until windows brought them back.

## Improvement moves (polynomial)

The build runs these in order of cost. After any one makes progress, it starts again from the cheapest.

- **`extend`, Pósa extension.** An end of the line touches a piece: append that piece's longest stretch from the touched vertex. O(deg).
- **`take`, segment insertion.** Consecutive line vertices L[i] and L[i+1] both touch the same piece: insert the stretch of that piece between them, the longest such stretch over the whole line. This is the insertion step of TSP insertion heuristics (Rosenkrantz, Stearns and Lewis 1977) and of Or-opt (Or 1976), applied to a stretch. For one vertex it is the "absorption" step of the absorbing method (Rödl, Ruciński and Szemerédi 2006). One map of index ranges per gap makes a pass O(m). The first version was O(n²).
- **`give`, path merging (removed).** The ends of two pieces touch: join them into one piece. Fewer, longer paths in the cover. Karp's patching (1979) does the same for cycles. Removing it found 6 more FHCP ≤ 2000 graphs in 20% less time: it locked pieces together before `extend` and `take` could place them better.
- **`rotate`, Pósa rotation** (Pósa 1976). The tail touches L[i]: reverse L[i+1 .. end], and L[i+1] becomes the new tail, with the same vertices on the line. It prefers new ends that touch a piece, or the other end when the line is complete, and never returns to an end already seen at the current line length. That rule (tabu-like) is what makes it stop: at most n rotations per length.

**Measured:**

- **Against a plain Pósa solver** (random extension and rotation, the `posa` baseline): choosing which end and which stretch to use already beats it (97.9% against 94.7% on default random graphs, step 2).
- **`take` and `give`:** add about a point on small graphs. They matter on large graphs only once the BFS starting line gives them long pieces.

## Exact search on bounded windows

When the cheap moves are stuck, a small part of the problem is solved exactly. This is large neighbourhood search (Shaw 1998): destroy a bounded part of the solution and rebuild it optimally.

- **`window`:** for each piece, a window made of the piece, the line stretch around where it attaches, and other pieces touching that stretch. The exact search looks for a path through all of it that keeps the stretch's two inner ends, and the path replaces the stretch. Each piece tries a window of ≤ 12 vertices first, then one of ≤ 20.
- **`closeWindow`:** the line holds every vertex but its ends don't touch. The window is the line's first and last stretches, searched for a path that closes the cycle. A line of ≤ 20 vertices is searched whole, so on small graphs this is an exact cycle search.

The exact searches, on a window of k vertices with one bitmask word per vertex:

- **k ≤ 12: backtracking** that cuts a branch as soon as an unvisited vertex has fewer than 2 ways in and out left (1 if it may end the path).
- **k = 13–20: Bellman–Held–Karp** dynamic programming over subsets (Bellman 1962; Held and Karp 1962). `reach[mask]` is a bitmask of every vertex a path from the start over exactly `mask` can end at, so one word per subset holds all the path ends: O(2^k · k) time, 2^k words (4 MB at k = 20).
- **Pieces as forced chains first:** an inner piece vertex may only step to its two piece neighbours, which prunes most paths. Only if that fails are pieces allowed to break.

Three things make windows affordable:

1. **A failed window is remembered** (`State.FailedWindows`). The build never changes `Adj`, so the same window (same vertices, ends and piece structure) would fail again. On a long line, every piece before the one that fits used to be searched again on every call.
2. **Fail fast:** a window where some vertex already lacks the edges a path needs is turned down before any search.
3. **Held–Karp tables are reused** (`sync.Pool`) instead of allocated per search.

**Measured:**

- **Accuracy:** windows made the seeded sets nearly exact (100% on default, 99.7–100% on sparse) and took FHCP from 33 to 40 found.
- **Cost:** they also made FHCP 4× slower (12.9 → 55.9 s). The three cost fixes brought that to 20.4 s and changed no answer.
- **`windowReach`** (windows that also took in pieces touching pieces already in them): did not fix the two sparse misses it was aimed at, which restarts fixed later, and never moved on a found FHCP graph in the stats run. Removed.

## Restarts and the choice of root

When the build is stuck, the line and pieces are cleared and the build starts again from another root, up to 100 times. The reduced graph and the failed-window memo carry over. This is multi-start local search.

**Measured:** the biggest gain of the whole project.

| FHCP ≤ 2000 | Graphs | One root (step 7) | Restarts (step 9) |
| --- | --- | --- | --- |
| Cubic | 53 | 0 | 34 |
| Degrees 3–4 | 181 | 29 | 94 |
| Dense | 11 | 11 | 11 |
| Hubs and other | 93 | 0 | 0 |
| **All** | **338** | **40** | **139** |

The seeded sets also reached 100% of their Hamiltonian graphs. The whole FHCP ≤ 2000 run took 20.6 minutes.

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

## Tried and dropped: backtracking on forced edges

Steps 8 and 10 added an exact search: branch on one edge (every cycle uses it, then none does), run propagation and the cut-vertex check after each choice, and undo a refuted branch through a trail of edge changes. This is DPLL-style search with Rubin's rules as the propagation.

**Measured:**

- **Hub graphs:** it was the only technique that found any. On the 115 graphs both runs covered, it found 12 of 26 hub graphs, where restarts found 0. Together the two methods found 70 of those 115 graphs, against 48 and 53 alone.
- **Speed:** finds were fast or never. 53 of step 8's 56 took under 1 s, none took 1–10 s, and 3 took 10–20 s.
- **Cost:** every graph it could not settle used the whole 30 s timeout, so the FHCP run went from 20 minutes to hours.

**Why it was dropped:** run to the end it is complete, but its cost is exponential in the worst case. For cubic graphs the best known exact algorithms take about 1.26^n steps (Eppstein 2007), around 10^50 at 500 vertices, and only the timeout bounds it. On the FHCP sizes it never finishes a proof of "no"; it only finds cycles when propagation leads almost straight to one. The solver stays polynomial apart from its constant-size windows.

## Tried and removed: hubs last

Step 13 (branching `v2`, removed afterwards since it changed no answer). A hub is a vertex of at least 3× the median degree. Each try first builds with the hubs' unforced edges hidden, from a root that isn't a hub, then restores them and builds on, so the hubs join the pieces left over.

**Measured** (FHCP ≤ 2000): no graph gained or lost; the 77 sparse hub graphs stopped timing out (5 → 0) and took 40% less time.

**Why it can't do more:** in most of the 529 sparse hub graphs every mesh vertex has exactly one hub neighbour, and without the hubs the mesh is 3-regular. A Hamiltonian cycle passes each of the k hubs once, so it splits the mesh into exactly k paths, each from one hub to the next. Building one long line through the mesh aims at the wrong shape, and choosing k paths whose ends meet the right hubs is the cubic problem with an extra matching constraint. 421 of the graphs have more than 20 hubs, beyond what an exact gluing step could handle.

## Main findings

1. **Which root the line starts from matters more than any single move.** Restarts from other roots raised FHCP ≤ 2000 from 40 to 139 found.
2. **Variety in the starting roots matters more than how good each start looks.** Ranking roots by their starting line, or spreading them by distance, both did worse than a seeded pseudo-random order.
3. **Long starting pieces are what make insertion and merging work** (BFS long-path decomposition: FHCP 0 → 22).
4. **Exact reductions are cheap and prove most "no" answers** in microseconds; they also helped FHCP (22 → 33).
5. **Exact search on small windows makes small graphs nearly exact,** at a cost that has to be managed: remembering failed windows made the solver 3× faster with no answer changed.
6. **Local techniques reach a wall on the sparse hub graphs,** 529 of the 1,001: a cubic mesh plus k hubs, where the cycle must split the mesh into exactly k hub-to-hub paths. Neither restarts nor building without the hubs first found any; only forced-edge backtracking did, and its exponential cost was not accepted.
7. **The techniques work in combination, not alone.** On FHCP ≤ 1000, each technique's solver alone finds 0 (windows), 1 (Pósa), 10 (reductions), 14 (path cover) or 66 (path cover with restarts); together they find 80.
8. **The answers never lie.** Across every step and dataset, no run claimed a cycle that isn't there or proved "no" on a graph that has one.

## Complexity

With n vertices and m edges, w = 64 (bits per word):

| Part | Cost |
| --- | --- |
| Reductions | O(n²/w + m) for propagation |
| Starting line | One BFS: O(n²/w) with bitset adjacency |
| `extend` | O(m) per call |
| `take` | O(m) per call |
| `rotate` | O(deg + n) per call, at most n calls per line length |
| A window search | O(2^20 · 20) at most: a constant, about 2·10^7 steps |
| A build | Polynomial: the line grows at most n times, each length allows at most n rotations, and each pass is polynomial |
| The whole run | At most 101 builds; every loop also stops at the time limit |

## References

- Bellman, R. (1962). Dynamic programming treatment of the travelling salesman problem. *Journal of the ACM*, 9(1).
- Bender, M. A., Farach-Colton, M. (2004). The level ancestor problem simplified. *Theoretical Computer Science*, 321(1).
- Eppstein, D. (2007). The traveling salesman problem for cubic graphs. *Journal of Graph Algorithms and Applications*, 11(1).
- Gonzalez, T. F. (1985). Clustering to minimize the maximum intercluster distance. *Theoretical Computer Science*, 38.
- Haythorpe, M. (2019). FHCP Challenge Set: the first set of structurally difficult instances of the Hamiltonian cycle problem. *Bulletin of the ICA*.
- Held, M., Karp, R. M. (1962). A dynamic programming approach to sequencing problems. *Journal of SIAM*, 10(1).
- Hopcroft, J., Tarjan, R. (1973). Dividing a graph into triconnected components. *SIAM Journal on Computing*, 2(3).
- Karp, R. M. (1979). A patching algorithm for the nonsymmetric traveling-salesman problem. *SIAM Journal on Computing*, 8(4).
- Or, I. (1976). *Traveling salesman-type combinatorial problems and their relation to the logistics of regional blood banking.* PhD thesis, Northwestern University.
- Pósa, L. (1976). Hamiltonian circuits in random graphs. *Discrete Mathematics*, 14(4).
- Rödl, V., Ruciński, A., Szemerédi, E. (2006). A Dirac-type theorem for 3-uniform hypergraphs. *Combinatorics, Probability and Computing*, 15(1–2).
- Rosenkrantz, D. J., Stearns, R. E., Lewis, P. M. (1977). An analysis of several heuristics for the traveling salesman problem. *SIAM Journal on Computing*, 6(3).
- Rubin, F. (1974). A search procedure for Hamilton paths and circuits. *Journal of the ACM*, 21(4).
- Shaw, P. (1998). Using constraint programming and local search methods to solve vehicle routing problems. *CP 1998*, LNCS 1520.
