# Branch & prune solver v1: what we built and what we found

As of 2026-12-05. Code: `backend/lib/Hamiltonian/branchPruner` and `backend/lib/structures/bfs`.

## Summary

The branch & prune solver (v1) now finds a Hamiltonian cycle on 96–100% of Hamiltonian test graphs with a random root, up from about 48% at the start of this work. Every cycle it reports is checked edge by edge against the graph, and none has been invalid.

| Graph size | Cycles found |
| --- | --- |
| n = 5–20 | about 99.9% |
| n = 5–84 | about 96% |

The failures that remain depend on the root, not the graph: every failing graph was solved from other roots. Starting from the highest-degree root and retrying the next ones found a cycle on all 3600 test graphs (n = 5–200) within 7 roots. Neither the root choice nor retries is in v1.

## How v1 works

```
Build the BFS tree                 from the root; the rest become cross edges
        │
Walk the branches: take  ◄──┐      takeBetween, takeUnder, rotateUnder
        │                   │
Give the detached pieces    │      giveBetween, giveUnder
        │                   │
        ├── something moved ┘      (up to n passes)
        │ nothing moved
Cut every fork, give again         the tree and every piece become plain lines
        │
All n vertices on the line? ◄──────────────┐
        │ no                               │ piece hung: check again
        ├──► Extension search ─────────────┘   rotate ends until one touches a piece,
        │         │ no end reaches a piece     hang it there (under the root too), give
        │         ▼
        │    No cycle found
        │ yes
Closing search                     rotate the ends until they are adjacent
        │ ends adjacent      (none close → No cycle found)
Hamiltonian cycle
```

The take-and-give loop runs at most n passes, the extension loop at most n times, and each search tries at most n² pairs of line ends.

- **Take** (`walkBranches`): each branch pulls stretches of other branches into itself, between a vertex and its parent or son, or under a leaf. What hung below a moved stretch is left detached.
- **Give** (`give`): detached pieces go back between two tree vertices or under a leaf.
- **`rotateUnder`**: a leaf where nothing fits is rotated once; the rotation is kept only if a take then succeeds.
- **The searches** (`searchLine`): each one tries three moves on a copy of the tree, breadth first. It rotates an end inside its half, rotates across the root (`hangUnder`), or splits at the root when the root is an end (`splitAt`).

## Changes to the BFS tree

The tree (`lib/structures/bfs`) gained rotations and a deep copy. Every move keeps only the fields the solver reads in sync.

| Function | File | What it does |
| --- | --- | --- |
| `PosaRotation(v, bAdj)` | `posaRotations.go` | `a → b → x → y → c` with `c` adjacent to `b` becomes `a → b → c → y → x`. If `c` has sons it forks, and `y → x` becomes a new branch. The stretch must be one chain with one label |
| `SimpleRotation(v)` | `posaRotations.go` | `a → b → c` with `c` adjacent to `a` becomes `a → c → b`. It is `PosaRotation` with the grandparent as the pivot |
| `Copy()` | `tree.go` | A deep copy of the tree. The rotation search tries each move on a copy instead of undoing it |
| `AddCross`, `DelCross`, `Link`, `Cut`, `SetBranch`, `ChainBetween`, `TailOf`, `IsAncestorBranch`, `Attached`, `Detached` | `edit.go` | The edit helpers every move is built from |

One rotation costs O(n): the walk up and the reversal are linear in the stretch, and the cross-edge updates are linear in the degree.

### Kept in sync, and left stale

- **Kept in sync by every move:** `Parent`, `Sons`, `Cross`, `VertBranch`, `BranchHead`.
- **Set by the BFS only, never updated:** `BranchParent`, `BranchTail`, `VertDepth`, `Level`.
- No move reads the stale fields. If one is ever needed, a `reconstruct` pass walking down `Sons` from the root can rebuild them in O(n).
- The drawers in `lib/structures/graphs/drawer` read `Level`, so drawing a pruned tree places vertices at their original BFS depths.

## What we tried

Three changes made v1 what it is: the closing search, the extension search and cutting forks. Each idea was built as a separate dev copy and run on the same 3000–6000 graphs as v1, and every cycle was checked against the graph. Results are cycles found on Hamiltonian graphs; the graphs aren't seeded, so differences of a few dozen are noise.

| Version | What it added | Result | Kept |
| --- | --- | --- | --- |
| `rotateUnder` | One rotation at a stuck leaf during the walk, undone if no take follows | 48% → 74% on n = 5–20 | Yes, in v1 |
| dev | Leftovers of a moved stretch stay attached instead of detached | +1–3%, 1.5–4× slower, the walk needed a cap to end | No |
| dev2 | Closing search: rotate the ends of a full line until they are adjacent | 75% → 89% (n = 5–20), 51% → 64% (n = 5–44) | Yes, via dev4 |
| dev3 | dev + closing search | 91% and 67%, but 3–4× slower than dev2 | No |
| dev4 | dev2 + extension search: rotate until an end touches a missing piece, hang it, repeat | 96% (n = 5–20), 92% (n = 5–44) | Yes, promoted |
| dev5 | Cut every fork into plain pieces before the search | 96% → 99.7%, 92% → 97.4%, 86% → 93.8% (n = 5–84) | Yes, promoted |
| dev6 | dev5 + join pieces end to end before giving them | Same as dev5 | No |
| dev7 | At each fork keep the son with the most vertices, cut the rest | Same as dev5, and some forks came back | No |
| dev8 | `give` tries a piece from its top, then reversed from its tail | Same as dev5, up to 1% worse | No |
| dev8s, dev8o | dev8 + join a trimmed leftover to the shortest piece / the piece with the fewest attachment options | Same as dev5 | No |
| v1 without `rotateUnder` | Rely on the search alone | Same hit rate, 10–40% slower | No, `rotateUnder` stays |
| dev9 | The search also stops where a missing piece fits inside the line | No change | No |
| dev10, dev11 | Forced edges: a vertex with two edges keeps both, enforced in every move | n = 5–84: about 2800 → 1650 of 3000 | No |
| Forced edges, seed only | Degree-2 leaves take their second neighbour as a son before the walk | No change | No |
| Forced edges, walk only | The guard is on during the walk, off for the search | +0.3–0.9% for 20–30% more time | No |
| Forced edges, search only | The guard is on during the search only | n = 5–84: 2823 → 2403 | No |
| dev12 | Keep up to k = 2, 4 or 8 different lines per pair of ends | No change, 15–25% slower | No |
| dev13 | A piece can hang under the root when the root is an end of the line (`hangUnderRoot`) | n = 5–84, random root: 3744 → 3830 of 4000, same time | Yes, promoted |
| dev14 | dev13 + join pieces with adjacent ends after each extension | +4–5 graphs of 4000 | No |
| Highest-degree root | Start from the vertex with the most edges instead of a random one | n = 5–84: 3740 → 3855 of 4000 (lowest-degree root: 3674) | Not adopted |
| Retries | Try the next-highest-degree roots until one works | 100% of 3600 graphs within 7 roots | Not adopted |

## Bugs found and fixed

| Bug | Cause | Fix |
| --- | --- | --- |
| `IsAncestorBranch` looped forever | When a fork loses a son, the son it keeps can still head its own branch. `PosaRotation` reversed a stretch holding two labels, and a branch head ended up below vertices of its own branch | `PosaRotation` refuses a stretch whose vertices don't all share one label |
| The walk never ended once the tree was a cycle | `rotateUnder` kept rotating a finished cycle, every rotation still counted as a cycle and as a move, and the walk followed the new son forever | `rotateUnder` does nothing when the tree is already a cycle |
| The walk never ended when leftovers stayed attached (dev) | The walk met the pieces it had just moved and moved them back and forth, creating about 400 000 branch ids on one graph | Each chain walk capped at n vertices for the experiment; the approach was dropped |
| A piece got joined to itself (dev8s, dev8o) | A splice can leave two leftovers. After the first was joined onto the second, the loop tried to join the second, which was now inside the first's piece, and `Sons` formed a loop | Skip a leftover that is no longer the top of its own piece; the approach was dropped |

## Where it still fails

Every failure is the rotation search running out of lines to try: it already tries every pair of ends it can reach, so a bigger search did not help (dev12). The patterns below come from 4000 graphs with n = 5–84 and a random root, before the root-end fix.

| Pattern | What was measured |
| --- | --- |
| The root fails, not the graph | Every failing graph was solved from at least 14 other roots, and from 80% of its roots on average |
| Low-degree roots fail | Failure rate by root degree: 2 → 16.2%, 3 → 8.1%, 4 → 6.1%, 5 → 3.4%, 6 or more → 0% |
| Size | Almost no failures below n = 25; 10–20% at n = 65–84 |
| A hard density band | Failure rate by edges per vertex: 1.0 → 1.7%, 1.2 → 13.6%, 1.4 → 11.8%, 1.6 → 5.7%, 1.9 → 0.3% |
| Missing vertices are chains of degree-2 vertices | Two thirds of the missing vertices have two edges, mostly to other missing vertices; pieces average about 10 vertices and touch the line only at their two ends |
| The line uses the wrong edges | In full lines that never close, the line uses the graph's extra edges in place of the planted cycle's; a rotation swaps one edge, and no chain of swaps reaches adjacent ends |
| LIST graphs depend on neighbour order | The same graph and root can fail or succeed between runs, because the list graph stores neighbours in Go maps |

### The root-end blind spot (fixed)

A root with only two edges stays an end of the line forever: `splitAt` needs a second line neighbour, and it has none. If its other neighbour was left out, nothing could hang it there, because the extension skipped the root end.

```
root 4 (edges to 3 and 5)    line: 9 0 1 6 7 8 2 3 4
missing: 5 (edges to 4 and 6)
```

`hangUnderRoot` now hangs 5 from the root as its second son, and the closing search finishes the cycle. This removed about a third of the failures with a random root. It adds little with the highest-degree root, which rarely has only two edges.

### Restarting from another root

A different root gives a different BFS tree and a different starting line. Trying up to R roots, spread over the vertices, and stopping at the first cycle:

| Roots tried | n = 5–44 | n = 5–84 |
| --- | --- | --- |
| 1 (v1 today) | 2930 of 3000, 1.16 s | 2804 of 3000, 6.03 s |
| up to 2 | 2991, 1.18 s | 2954, 6.80 s |
| up to 3 | 2999, 1.21 s | 2989, 6.86 s |
| up to 5 | **3000, 1.21 s** | **3000, 6.90 s** |

Restarts only run on the graphs that failed, so the time barely grows. On a graph with no Hamiltonian cycle every try fails, so it costs R full runs. Ordering the roots by degree, highest first, needed at most 7 roots on 3600 graphs with n = 5–200. Retries were not adopted; reaching 100% without them needs a move stronger than a single rotation.

### Open questions

- A stronger move than one rotation, such as swapping two edges at once or undoing an earlier placement, for the lines that use the wrong edges.
- Test against a standard set: the FHCP Challenge Set (about 1000 hard Hamiltonian graphs) needs a loader for its TSPLIB-style `.hcp` files.
- v1 cannot prove a graph is not Hamiltonian; its "no" means "not found". A real "no" needs cheap checks plus an exact fallback, and graphs like Petersen need the exact fallback.
- The search copies the whole tree for every move it tries. That dominates the time on large graphs (about 6 s for 3000 graphs with n up to 84); exact undo moves would remove the copies.
- Forced edges may be more useful for proving a graph has no Hamiltonian cycle than for finding one.

## Files and credits

All solver code is under `backend/lib`. Functions written by Claude, without a major design influence from the author, carry the comment `// Function created by claude`.

| File | Holds | Created by Claude |
| --- | --- | --- |
| `Hamiltonian/branchPruner/v1.go` | `splice`, take and give moves, `rotateUnder`, `walkBranches`, `prune`, `isCycle`, `V1` | `firstNextTo`, `rotateUnder`, `prune`, `isCycle` |
| `Hamiltonian/branchPruner/extend.go` | Line search: `lineEnds`, `splitAt`, `hangUnderRoot`, `nextLines`, `searchLine`, `cutForks`, `extendLine` | `lineEnds`, `hangUnderRoot`, `nextLines`, `searchLine`, `closes`, `pieceNextTo` |
| `Hamiltonian/branchPruner/v1_test.go` | `TestV1CyclesAreValid`: 3000 random graphs, every cycle checked against the graph | — |
| `structures/bfs/posaRotations.go` | `PosaRotation`, `SimpleRotation` | — |
| `structures/bfs/tree.go` | The tree, `NewBranch`, `Copy` | `assignBranches`, `NewBranch`, `Copy`, `cloneAll` |
| `structures/bfs/edit.go` | The edit helpers | All except `IsAncestorBranch` |

The author's designs, left unmarked even where Claude wrote most of the code: `splice`, `give`, `giveBetween`, `giveUnder`, the take moves, `hangUnder`, `IsAncestorBranch`, `PosaRotation`, `SimpleRotation`, `splitAt` (ending in two branches from the root), `cutForks` (cutting every fork) and `extendLine` (rotating until missing vertices fit, then closing).
