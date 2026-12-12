# Hamiltonian cycle solvers: change log

How the project's heuristic Hamiltonian cycle solver got to [the branching solver](BranchingSolver/BranchingSolver.md):
the two solvers before it, then each step of the branching solver, what it measured, and what was removed and why.
Oldest first. The docs only describe the code as it is now; everything that is gone is summarised here.

Nothing is lost: the removed code and the full write-ups are in git history.

| What | Where |
| --- | --- |
| branchPruner and branchShift code | `git show 26c00b7^:backend/lib/solvers/hamiltonian/branchPruner/` (and `branchShift/`) |
| Their write-ups (idea, implementation, experiments, references) | `git show c06ba5f:docs/HamiltonianCycleAproaches/BranchPruner/` (and `BranchShift/`) |
| Every part removed from the branching solver (cuts, split, `give`, `windowReach`, hubs last, `compact`, the small window, the free-piece retry) | `git show 45ec3eb:backend/lib/solvers/hamiltonian/` |
| The branching solver's step-by-step experiments log | `git show c06ba5f:docs/HamiltonianCycleAproaches/BranchingSolver/BranchingSolverExperiments.md` |
| The variant patches of 2026-12-11 and their runner | `git show c06ba5f:backend/lib/solvers/hamiltonian/branchingSolver/variants/README.md`, `git show c06ba5f:tools/runVariants.sh` |

Datasets, used throughout:

- **default:** 3,000 graphs of 8–14 vertices, average degree 3.2; 2,816 have a cycle.
- **sparse:** 2,000 graphs of 15–26 vertices, average degree 2.65; 1,718 have a cycle.
- **FHCP ≤ 2000:** the 338 graphs of the FHCP challenge set with at most 2,000 vertices, all Hamiltonian, 30 s timeout.

Half of each seeded set is random graphs and half has a planted cycle; brute force gives the ground truth. **No version
of any solver ever claimed a cycle that isn't there**, or proved "no" on a graph that has one.

## 1. Branch & prune (branchPruner)

The user's original design. A BFS tree from a root; a Hamiltonian cycle cut at the root is two branches that meet at the
bottom, so the tree is turned into that line by three moves: **take** stretches of other branches, **give** the leftovers
to other branches, and **rotate** (Pósa) when nothing else fits. A line that won't close gets a **repair**: 2-opt moves
on every line the rotations reach. Degree-2 forcing (`forcedEdges`) proves some "no" answers.

- **Generated graphs:** 100%, and 0 misses from every root on 25,480 small Hamiltonian graphs.
- **FHCP ≤ 2000:** 230 of 338 (233 with a later fork cut), 47 misses, 61 timeouts in `repair`; peak memory 1.3 GB.
- **Why it was replaced:** every move had to keep the tree's maintained fields (depths, labels, branch ids) in step,
  and most of the cost and the bugs were there. `repair` tried every move on every line, so a line that couldn't close
  ran to the timeout. Its own assessment listed the next directions, and the branching solver took two of them:
  restarts from many roots, and using the forced edges up front.

## 2. Branch shift (branchShift, V1–V8)

Back to the core of branch & prune on a **DFS tree**: grow one line from the root by shifting stretches of other branches
into it. V2 added exact window repair, V3 2-vertex cuts, V4 a Warnsdorff DFS, V5 free lines merged by Pósa moves, V6
forced-edge propagation, V8 the simplified version.

- **Generated graphs:** 99.3% / 99.6% of the cycles on sparse random / planted (V6); 272 of 282 "no" proved.
- **FHCP:** 15 of 1,001. The DFS line started at 1–2% of the graph, and 93% of the vertices off it had no neighbour on it,
  so no window could reach them.
- **Why it was replaced:** the same maintained-field cost as branch & prune (the `DfsTree` kept lowpoints and labels),
  and the DFS line was too thin. The branching solver went back to a BFS tree.

## 3. Branching solver: steps 1–13

One `State` (a line and pieces off it, nothing to repair after a move), every idea a small stage, every technique also
its own solver. Built and measured one step at a time on 2026-12-10.

| Step | Added | default random | default planted | sparse random | sparse planted | FHCP ≤ 2000 found | FHCP total time |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pósa baseline | | 94.7% | 92.3% | 85.5% | 78.3% | 0* | |
| 2 | `extend`, `rotate` | 97.9% | 98.4% | 87.7% | 89.6% | 0* | 0.3 s* |
| 3 | `take`, `give` | 98.3% | 98.6% | 88.9% | 91.8% | 0 | 17.8 s |
| 3b | BFS starting line | 96.4% | 97.0% | 90.4% | 87.7% | 22 | 18.7 s |
| 4 | propagation, cut vertex, 2-cuts | 98.6% | 98.8% | 93.2% | 92.3% | 33 | 12.9 s |
| 5 | windows, exact searches | 100% | 100% | 100% | 99.7% | 40 | 55.9 s |
| 6 | split and stitch | 100% | 100% | 100% | 99.8% | 40 | 57.9 s |
| 7 | cheaper windows, `windowReach`, early split stop | 100% | 100% | 100% | 99.8% | 40 | 20.4 s |
| 8 | backtracking (reverted) | 100% | 100% | 100% | 100% | 56 of the first 143† | hours |
| 9 | restarts from seeded random roots | 100% | 100% | 100% | 100% | **139** | 20.6 min |
| 10 | restarts, then backtracking (reverted) | | | | | 4 more than 9 on the first 21† | hours |
| 11 | best-ranked roots (reverted) | | | | | 65 against 9's 74 on 171† | |
| 12 | farthest-first roots (reverted) | 100% | 100% | 100% | 100% | 126 | 22.0 min |
| 13 | hubs last (removed) | | | | | 139 | 16.2 min |

\* A partial run (245 graphs; Pósa timed out on many). † A partial run, against the previous step on the same graphs.

- **Step 1, the state and the checks:** `State`, `Bitset`, `Outcome`, `pathcover.Check` after every stage, the
  brute-force cross-check and the known-graph table.
- **Step 2, `extend` and `rotate`:** choosing which end and which stretch beats Pósa's random choices (97.9% vs 94.7%).
- **Step 3, `take` and `give`:** `take`'s first version was O(n²); `Pos` holding the index inside pieces made it O(m).
  Nothing on FHCP: with one-vertex pieces there is little to take.
- **Step 3b, the BFS starting line:** FHCP 0 → 22. Long pieces are what make `take` work on big graphs. Planted graphs
  dropped: ties had been following the generator's `0 → 1 → …` cycle by luck.
- **Step 4, reductions:** `propagate`, `cutVertex`, `twoCut`. FHCP 22 → 33; graphs without a cycle 2–3× faster, most
  proved "no" before any line exists.
- **Step 5, windows:** exact search (backtracking ≤ 12, Held–Karp ≤ 20) on a piece plus the line stretch around it,
  and `closeWindow` on a complete line. Small graphs became nearly exact and FHCP 33 → 40, but 4× slower.
- **Step 6, split and stitch:** at a balanced 2-vertex cut, each side solved as its own instance. One sparse graph
  gained; on FHCP 27 graphs 1.5× faster and 23 1.5× slower, no answer changed.
- **Step 7, cheaper windows:** failed windows remembered (`FailedWindows`), a degree check before Held–Karp, the
  Held–Karp table reused, ≤ 12-vertex windows first, `windowReach`, and splits that stop early. FHCP 57.9 → 20.4 s with no
  answer changed.
- **Step 8, backtracking on forced edges:** the only technique that ever found hub graphs (12 of 26 on its sample), but
  every graph it couldn't settle used the full 30 s. Reverted: its cost is exponential, bounded only by the timeout.
- **Step 9, restarts:** when the build is stuck, start over from a root drawn from a seeded generator, up to 100 times.
  **FHCP 40 → 139**, none lost (cubic 0 → 34, degrees 3–4 29 → 94), and every Hamiltonian graph of both seeded sets.
  The biggest gain of the project. This became the final pipeline.
- **Step 10, restarts then backtracking:** 4 more graphs on a 21-graph sample, but every shared miss took the full 30 s.
  Reverted.
- **Step 11, best-ranked roots:** worse (65 vs 74). Neighbouring roots build nearly the same tree, so the top-ranked
  roots were variations of one start. Reverted.
- **Step 12, farthest-first roots** (Gonzalez 1985): worse (126 vs 139), mostly on cubic graphs (34 → 25); the two orders
  found different graphs (149 together). Reverted. Its full FHCP run, all 1,001 graphs: 179 found, 389 timeouts.
- **Step 13, hubs last** (branching `v2`): build with the hub edges hidden first. No graph gained or lost; hub graphs
  stopped timing out (5 → 0). Removed: a cycle passes each of the k hubs once, so the mesh must be covered by exactly k
  hub-to-hub paths, and building one long line aims at the wrong shape.

Each technique alone, FHCP ≤ 1000 (171 graphs, 30 s, step 12 code): `branching` 80, `pathcover-restarts` 66, `pathcover`
14, `reductions` 10, `posa` 1, `windows` 0. Every graph the techniques found alone (76 together) was also among
branching's 80.

## 4. Pruning by the stats (2026-12-11)

`branching-debug` counts how often each stage made progress (`BRANCHING_STATS`). Rule: a part goes if removing it
doesn't change which graphs are found.

- **`compact` and the `Config` version** folded into one plain-call `v1`: same answers graph by graph (126 and 126).
- **Hubs last (`v2`)** removed: it changed no answer (step 13).
- **`windowReach`** removed: on FHCP ≤ 2000 it placed pieces 53 times on 23 graphs, none found, and never moved on a
  found graph.
- **`cutVertex`, `twoCut`, split and stitch** removed: all 450 "no" proofs on default, sparse and FHCP ≤ 2000 came from
  `propagate`. `cutVertex` never fired, `twoCut` removed one edge on one graph that was found anyway, and the split
  proved nothing; the 411 small graphs it closed first are closed by the build without it.
- **`FarthestRoot`** removed with step 12.

## 5. Variants (2026-12-11)

Each candidate was a patch against the code (`tools/runVariants.sh` built and ran them in parallel), compared graph by
graph with the unpatched code where both runs finished. Default and sparse: every variant found exactly the same graphs.

| Variant | FHCP ≤ 2000 found (where both finished) | Lost | Gained | Time vs base | Outcome |
| --- | --- | --- | --- | --- | --- |
| No free-piece retry in the window search | 138 of 325 (base 138) | 0 | 0 | 27.7 vs 29.2 min | Removed |
| No ≤ 12-vertex window, only the ≤ 20 one | 138 of 325 (base 138) | 0 | 0 | 29.2 vs 29.2 min | Removed |
| No `give` | 141 of 322 (base 135) | 11 | 17 | 22.5 vs 28.7 min | Removed |
| 1,000 restarts instead of 100 | 156 of 214 (base 138) | 0 | 18 | 15.5 vs 3.4 min, 123 timeouts | Became the `-restarts` flag |
| First line from a DFS tree | 21 of 311 (base 138) | 106 | 3 | 35.3 vs 29.2 min | Kept as `branching-dfs` |

- **`give` steered each try to a worse line:** it locked pieces together before `extend` and `take` could place them
  better. Without it, 6 more graphs in 20% less time.
- **Together** (no `give`, no retry, no small window) the code found 141 graphs in 14.5 min with 9 timeouts, the same
  graphs as without `give` alone.
- **1,000 restarts:** the 18 gained graphs took a median of 1.2 s; the graphs it misses run to the timeout instead of
  stopping at about 2 s. The restart count is now an argument (`-restarts`), not a constant.
- **DFS line:** its misses come close (the best line holds 98.4% of the vertices at the median), but only 83 of 338
  runs ever had a complete line (BFS: 246). It leaves short pieces far from their neighbours on the line, which `take`
  can't place: 5× the `take` calls, 4× the rotations, and 0 of 53 cubic graphs (BFS: 34). A DFS
  tree follows parent links, not levels, so a piece's neighbours on the line are scattered along it.
- **`branching-notree`** (no starting tree: every vertex its own piece) was added alongside, for the final comparison.

The variant patches and their runner were removed once the round was applied; `tools/runFinal.sh` runs the final
comparison.

## 6. Rotation closure (2026-12-11)

Why did branch & prune find 230 FHCP ≤ 2000 graphs and the branching solver 141? The stats answered it. Every one of
the branching solver's 101 cubic and degree 3–4 misses had a line through every vertex that never closed, while branch
& prune's misses never reached a complete line. Branch & prune closed its lines with `closeLine`: a breadth-first
search over every Pósa rotation of both ends, up to n² pairs of ends. The branching solver only had `rotate`, one
greedy path of at most n rotations per line length, and `closeWindow`, which reorders the first and last 20 vertices.

`closeRotations` (`pathCover/core/closeRotations.go`) brings the search back as one stage. FHCP ≤ 2000, 100 restarts,
30 s, compared graph by graph with the code before it:

| Variant | Degrees 3–4 (181) | Cubic (53) | Found | Time | Outcome |
| --- | --- | --- | --- | --- | --- |
| Before (`rotate` and `closeWindow` only) | 91 | 39 | 141 | 14.5 min | |
| Pósa's two levels: the tail's rotations, then the head's from each | 94 | 42 | 147 | 21.4 min | Replaced |
| Both ends in any order, before `rotate` | 178 | 51 | 240 | 26.0 min | Moved after `rotate` |
| **Both ends in any order, after `rotate`** | **179** | **50** | **240** | 27.6 min | **Kept** |
| Same, capped at 4·n lines per search | 95 | 42 | 148 | 22.5 min | Reverted |

- **Both ends, in any order:** the closings need rotations of either end after the other has moved; the two-level
  search reached few of them.
- **After `rotate`:** the same graphs, and simpler code. The search runs only once the greedy walk has run out, and when
  it fails no stage can move a complete line, so the try ends without any guard.
- **No cap:** a capped search gives up and restarts sooner, and lost 95 graphs. The closings lie deep in the search, and
  other roots don't replace it.
- **The cost:** on the 139 graphs found both before and after, 93 s → 494 s. A large graph that a few cheap restarts
  used to close in under 0.5 s now closes in one search of up to about 20 s on its first try. Peak memory: 120 MB per
  process on FHCP ≤ 2000, 560 MB at about 8,000 vertices.
- **Restarts:** 164 of the 240 close on the first try. 2 cubic graphs found before now time out (graph201, graph270).
- **Default and sparse:** unchanged, every Hamiltonian graph found and no false claims.

The two biggest gains of the project are now restarts (40 → 139) and the full rotation search (141 → 240). What is
left is the hub graphs (0 of 93 at ≤ 2000 vertices) and time on the largest graphs.
