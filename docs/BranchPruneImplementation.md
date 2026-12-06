# Branch & Prune v1: implementation

How v1 is built: every function a run calls, in the order it calls them, and why each one is there. For the idea behind it, see [BranchPruneIdea.md](BranchPruneIdea.md) ([español](BranchPruneIdea.es.md)).

All paths are relative to `backend/`:

| Package | Files |
| --- | --- |
| `lib/solvers/hamiltonian/branchPruner` (`bp`) | `dispatcher.go`, `v1.go` (take and give), `extend.go` (extend and close the line), `repair.go` (when the line won't close), `v1_test.go`, `repair_test.go` |
| `lib/structures/bfs` | `tree.go` (the tree and read helpers), `edit.go` (edit helpers), `posaRotations.go` |

The **Credit** columns follow `AGENTS.md`: *user* for the user's designs, *claude* where the code carries `// Function created by claude`.

## Vocabulary

| Term | Meaning in the code |
| --- | --- |
| **Tree edge** | `Parent[v]` / `Sons[v]`. Each vertex has one parent: the first one the BFS found. |
| **Cross edge** | `Cross[v]`: every graph edge that is not a tree edge (extra parents and same-level edges). Stored on both ends. Moves turn tree edges into cross edges and back. |
| **Branch** | `VertBranch[v]`: a label. A new branch starts at every fork (a vertex with more than one son); an only son keeps its parent's label. The root's chain is branch 0. |
| **Chain** | `v` and everything below it through only sons, ending at a leaf or a fork (`ChainFrom`). |
| **Piece** | A part cut off the tree: its top is its own parent and is not the root. `Detached()` lists the tops; `Attached(v)` says whether `v` hangs from the root. |
| **Line** | The tree when the root has one or two sons and each is a chain that ends in a leaf. Its ends are the two leaves, or the root and the leaf. |
| **Cycle** | A line that covers all `n` vertices (at least 3) and whose ends are adjacent (`isCycle`). |

## Call tree

```
V1
├─ bfs.CreateBfsTree ─ assignBranches                      build the tree
├─ prune
│  ├─ loop, at most n passes:
│  │  ├─ walkBranches ─ takeAt (each vertex of each chain)  TAKE
│  │  │                 ├─ takeBetween ─ splice, give
│  │  │                 ├─ takeUnder ─ hangUnder ─ splice, give
│  │  │                 └─ rotateUnder ─ PosaRotation, takeUnder     ROTATE (a stuck leaf)
│  │  ├─ give(Detached) ─ giveBetween (firstNextTo, splice)          GIVE
│  │  │                   └─ giveUnder
│  │  └─ stop when nothing moved or isCycle
│  └─ extendLine
│     ├─ cutForks, give
│     └─ until isCycle:
│        ├─ searchLine(touches) ─ nextLines ─ PosaRotation / hangUnder / splitAt    ROTATE (the line's ends)
│        ├─ hangUnderRoot or hangUnder, give
│        └─ once all n vertices are on the line: searchLine(closes), then stop
└─ repair                                                  only when prune left no cycle
   ├─ mergePieces, extendMerged                            JOIN touching pieces, extend again
   ├─ noCycleForced                                        PROVE "no cycle" when degree-2 vertices allow it
   └─ for every line searchLine(collect) reaches, every cross edge a ┄ c:
      ├─ flip(a, c) or swapTails(a, c), on a copy          TAKE inside a branch / SWAP the halves' tails
      └─ mergePieces, extendMerged(seen)                   keep the first copy that closes
```

## 1. Entry: `dispatcher.go`, `V1`

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `GetSolver(version)` | user | Returns the `SolverFunc` for `version`; `""` gives `DEFAULT_VERSION` (`v1`). | The dispatcher pattern every solver follows, so the bench and future routes can choose a version by name. |
| `versions["v1"]` | user | Unpacks `(g graph.Graph, root uint32, errorOnDisjointed bool)` and calls `V1`. | `SolverFunc` takes `...any`; this keeps `V1` typed. |
| `V1(ctx, g, root, errorOnDisjointed)` | user | Builds the tree, runs `prune`, then `repair`, and returns `isCycle`. | The typed entry point. `false` means "not found" (sometimes proven: see `noCycleForced`), not "none exists". |

`V1` asks the BFS for at least 2 edges per vertex (`req = 1`), so a vertex with one edge or none stops the run with an error, as in brute force. The graph is read through the `Graph` interface and is not converted to a bitmap.

## 2. Build the tree: `bfs.CreateBfsTree`

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `CreateBfsTree(g, root, req, errorOnDisjointed)` | user | A BFS from `root`. An unvisited neighbour becomes a son; a visited one that is not the parent becomes a cross edge. Fills `Level` and `VertDepth`. | The tree is the starting shape: a cycle through the root shows up in it as two branches going down from the root. |
| `assignBranches(v)` | claude | After `v` is dequeued, an only son keeps `v`'s branch; with several sons, each one starts a new branch. | Moves work on branches. A branch is a run of vertices with no forks in it, the pieces the take and give moves cut and join. |

Cost: one read of each vertex's neighbours. O(n + m) on a list, O(n²/64) on a bitmap, O(n²) on a matrix.

## 3. Take, give and rotate a stuck leaf: `prune` (`v1.go`)

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `prune(ctx, b, root)` | claude | Repeats `walkBranches` + `give(Detached())` until nothing moves or the tree is a cycle, at most `n` passes, then calls `extendLine`. Checks `ctx` on every pass. | The main loop. The cap is needed: branches take from each other, and two of them can pass the same stretch back and forth forever (see [the tug of war](BranchPruneIdea.md#tug-of-war)). |
| `walkBranches(b, root)` | user | For each son of `root` that still hangs there, walks its chain and calls `takeAt` on every vertex; at a fork it recurses into the fork's sons. | Visits every branch once per pass. It walks over a copy of `Sons`, because takes change them. |
| `takeAt(b, v, &cur)` | user | Collects `v`'s neighbours in other branches (one per branch). Tries, in order: insert above `v` (between its parent and `v`), insert below `v` (between `v` and its son), and, for a leaf, take under it or rotate. | Puts the three take moves at one vertex. After inserting above `v` it sets `cur` to the parent, so the walk passes over the inserted stretch too (the design's *rescan*). |
| `takeBetween(b, av, mr, famVert)` | user | `famVert` is `v`'s parent or son. It looks for a branch B where `famVert` has a neighbour `f` and `v` has a neighbour `a`; the stretch of B between them goes between `famVert` and `v`, oriented so each end sits next to its neighbour. Gives back what was left. | Cases 2 and 3 of the design: insert a stretch of another branch into an edge of this one. |
| `takeUnder(b, v)` | user | `v` is a leaf: for each neighbour `a` in another branch, hangs a stretch from `a` under `v` (`hangUnder`). Gives back what was left. | Case 1: extend the end of a branch. |
| `hangUnder(b, v, a)` | user | Moves under leaf `v` the stretch from `a` down to its tail when `a` has sons, or from `a` up to its branch's head when `a` is a leaf. | One helper for "hang what `a` drags along under `v`". The take, the extension and the rotation search all use it. |
| `rotateUnder(b, v)` | claude | `v` is a stuck leaf: tries a Pósa rotation on each vertex above it that it is adjacent to, then `takeUnder` at the new end. Rotates back if that doesn't help. Does nothing once the tree is a cycle. | The "rotate when there is no other option" step, done locally during the walk. Without it the hit rate is the same, but runs are 10–40% slower, because more work falls on the rotation search. |
| `splice(bt, target, source)` | user | The single primitive every move is built from. It cuts out the stretch `source.Start … source.End` (in either direction), turns what hung below it into detached pieces, and links the stretch between `target.Start` and its son `target.End`, or under `target.Start` when both are the same leaf. The old tree edge becomes a cross edge. | Every take and give is "move a stretch next to two vertices it is adjacent to". It refuses when the stretch contains an ancestor of `target.Start` (`IsAncestorBranch`), which would create a loop. |
| `give(bt, pieces)` | user | A stack of piece tops. For each top it tries `giveBetween`, then `giveUnder`, and pushes whatever that move left behind. A piece that fits nowhere stays detached. | The second step of the idea: vertices a take left behind go to some other branch. |
| `giveBetween(bt, top)` | user | For each attached vertex `x` the top touches, finds the first piece vertex `e` adjacent to `x`'s parent (or son) and splices the stretch `e … top` between them. | Same as the take between, seen from the piece. |
| `firstNextTo(bt, top, f)` | claude | The first vertex in the chain from `top` that is adjacent to `f`. | The other end of the stretch for `giveBetween`. |
| `giveUnder(bt, top)` | user | Hangs the piece under an attached leaf that its top touches. | The fallback when no edge of the tree fits the piece. |
| `isCycle(b, root)` | claude | `lineEnds` + every vertex covered + adjacent ends. | The stopping test for every loop. |

## 4. Extend and close the line: `extendLine` (`extend.go`)

When take and give stop, the tree may still have forks, pieces, or a full line whose ends don't meet. This phase is Pósa's rotation–extension method run over the tree.

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `extendLine(ctx, b, root, seen)` | user | `cutForks`, `give`, then repeats: if every vertex is on the line, search for closing ends and stop; otherwise search for an end that touches a piece, hang the piece there (`hangUnderRoot` if that end is the root, `hangUnder` otherwise) and `give` the rest. | Each round adds at least one vertex, so at most `n` rounds. |
| `cutForks(b, root)` | user | The root keeps its first two sons; every other vertex with more than one son loses all of them. Pieces get the same treatment. | Rotations only work on a line. After this the tree is a line through the root and every piece is a plain chain. Raised the hit rate from 96% to 99.7% (n = 5–20). |
| `lineEnds(b, root)` | claude | The two ends of the line and its vertex count, or `ok = false` if the tree is not a line. With one son, the root is an end. | Used by `isCycle` and by every search step. |
| `searchLine(ctx, b, root, goal, seen)` | claude | A breadth-first search over the lines one move apart (`nextLines`), on copies of the tree, until `goal(ends)` holds. Keeps that line. Each pair of ends is visited once, so it tries at most n² lines. Before searching, each half of the line gets its own branch label so rotations can run along a whole half. Checks `ctx` on every line. With a `seen` set it also skips every shape an earlier search already went through, and adds its own. `prune` passes `nil`. | One rotation is rarely enough. The search tries every pair of ends reachable by rotations. `seen` is what keeps `repair` affordable: its searches overlap about 99%. |
| `shapeKey(b)` | claude | The tree's `Parent` array as bytes. | The `seen` key: the parents fix the line and every piece. |
| `nextLines(b, root)` | claude | From each end `e` and each neighbour `a` of `e`: `splitAt` if `e` is the root, otherwise `PosaRotation(e, a)` and `hangUnder(e, a)`, each on a copy. | The moves of the search: a rotation inside one half, a rotation across the root (`hangUnder` takes the other half's stretch from `a` on), and a split at the root. |
| `splitAt(b, root, x)` | user | The root has one son and is adjacent to `x` further down the line: `x` and what hangs below it become the root's second son. | A Pósa rotation at the root end. Without it the root can never stop being an end. |
| `hangUnderRoot(b, root, x)` | claude | Makes `x` the root's second son (`Hang`) and gives each son a fresh branch label. If `x` was inside a piece, the part above it stays a piece. | Used by `splitAt`, and by the extension when the root end touches a piece. A root with two edges stays an end forever without it; adding it removed about a third of the failures with a random root. |
| `closes(b, e1, e2)` | claude | The ends are adjacent. | The `goal` of the closing search. |
| `pieceNextTo(b, e1, e2)` | claude | An end and a detached vertex next to it. | The `goal` of the extension search, and how `extendLine` finds where to hang the piece. |

## 5. When the line won't close: `repair` (`repair.go`)

`prune` can end on a line that rotations can't close, or with pieces no end reaches. It's greedy, so it can lock in edges the cycle doesn't use (see [the tug of war](BranchPruneIdea.md#tug-of-war)), and which ones depends on the root. `repair` runs only then.

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `repair(ctx, b, root)` | claude | If pieces touch, joins them and extends again. If that doesn't close the line and `noCycleForced` doesn't rule a cycle out, collects every line the rotations reach (a `searchLine` whose goal never holds) and tries `flip` and `swapTails` on every cross edge of each one, on a copy; each copy joins its pieces and runs `extendMerged` with one `seen` set shared by every try. Keeps the first copy that closes. Checks `ctx` before every try. | A rotation swaps one edge and always moves an end. These moves swap two edges anywhere on the line, so they undo what the greedy walk locked in. Every V1 miss found while testing every root was one move away from a line the rotations reach. |
| `flip(bt, a, c)` (`v1.go`) | user | The take inside one branch: `a → b → … → c → d` with `a ┄ c` becomes `a → c → … → b`. If `b ┄ d`, `d` and what's below it hang from `b` and nothing leaves the chain; otherwise they become a piece with its own branch label. Built from `Cut`, `PosaRotation(c, a)` and `Link`. | A 2-opt move that keeps both ends of the line, so rotations can't reach it. It fixed `tugOfWar` from roots 0 and 8. The loose case (no `b ┄ d`) fixed most of the remaining misses, where a piece had to fit between `b` and `d`. |
| `swapTails(bt, u, q)` | claude | `u` (son of `p`) in one half of the line is adjacent to `q` (father of `w`) in the other: `u` and what's below it hang from `q`, and `w` and what's below it from `p`. If `p` isn't adjacent to `w`, `w`'s tail becomes a piece. | On the line it reverses the stretch from `p` to `q`, **root included**. `flip` needs `c` below `a`, so it can never reverse a stretch through the root; every miss left after `flip` needed exactly this. |
| `halfOf(bt, v)` | claude | The root's son whose half holds `v`, if the way up is one chain. | `swapTails` only swaps between the two halves of a line. |
| `mergePieces(bt)` / `joinPieces(bt, p, q)` | claude | Joins two pieces into one when an end of one touches an end of the other, turning either around; repeats until no two touch. | `give` only attaches a piece to the tree, never to another piece. A run of degree-2 vertices can end up as two pieces that only fit the line together. |
| `pieceChain(bt, top)` | claude | The vertices of a piece, top to tail, or `nil` if it forks. | `joinPieces` |
| `extendMerged(ctx, b, root, seen)` | claude | `extendLine`, then `mergePieces`, again while that joins something (at most `n` rounds). | Extending can leave pieces that only then touch each other. |
| `noCycleForced(b)` | claude | Degree-2 propagation on the graph's edges (read from the tree): a vertex with 2 edges left uses both, one with 2 forced edges drops the rest. Reports "no cycle" when a vertex is left with fewer than 2 edges, gets more than 2 forced, or the forced edges close a cycle shorter than `n` (a union-find over forced paths). | The only part that **proves** a "no": it only removes edges no cycle can use, so it never rejects a Hamiltonian graph. Without it, every graph with no cycle runs the whole repair. It proves 95% of the small random graphs with no cycle, and 30 of 32 in `devScaling`. |

## 6. Tree helpers (`lib/structures/bfs`)

Read helpers, in `tree.go`:

| Function | Credit | What it does | Used by |
| --- | --- | --- | --- |
| `ChainFrom(&v)` | user | Iterator over `v` and its only sons. It leaves `v` at the last vertex, and if the caller moves `v`, the walk continues from there. | `walkBranches` (the rescan relies on it), `lineEnds`, `SetBranch`, `TailOf`, `firstNextTo` |
| `OtherBranchNeighbours(v)` | user | `v`'s neighbours in other branches, through tree and cross edges. | `takeAt`, `takeBetween`, `takeUnder` |
| `FamilyOf(v)` | user | `v`'s parent and son inside its own branch. | `takeAt`, `giveBetween` |
| `SonsOf`, `Branches` | user | Checked access. | `walkBranches` |
| `NewBranch(head)` | claude | A fresh branch label. | Pieces, rotations, `hangUnderRoot`, `searchLine` |
| `Copy()` / `cloneAll` | claude | A deep copy. | `nextLines`: each candidate move runs on a copy |

Edit helpers, in `edit.go` (all claude except `IsAncestorBranch`):

| Function | What it does |
| --- | --- |
| `Link(p, s)` | `s` becomes the only son of `p`; their cross edge becomes a tree edge. |
| `Hang(p, s)` | `s` becomes one more son of `p`, keeping the others. Used where `p` can be the root. |
| `Cut(v)` | Detaches `v` from its parent; the edge becomes a cross edge and `v` tops a piece. |
| `AddCross`, `DelCross` | Add or remove a cross edge on both ends. |
| `SetBranch(v, id)` | Labels the chain from `v`. |
| `ChainBetween(a, b)` | The vertices from `a` down to `b`, or `nil`. |
| `TailOf(v)` | Last vertex of the chain from `v`. |
| `IsAncestorBranch(b, v)` (user) | Whether branch `b` holds `v` or one of its ancestors; walks up one branch at a time. |
| `Attached(v)`, `Detached()` | Whether `v` hangs from the root; the piece tops. |

Rotations, in `posaRotations.go` (user):

| Function | What it does |
| --- | --- |
| `PosaRotation(v, bAdj)` | `a → b → x → y → c` with `c` adjacent to `b` becomes `a → b → c → y → x`. If `c` had sons it forks, and the reversed stretch becomes a new branch. The stretch must be one chain with one label. O(length + degree). |
| `SimpleRotation(v)` | `PosaRotation` with the grandparent as the pivot. Not called by v1. |

### Fields moves keep in sync

- **Kept in sync:** `Parent`, `Sons`, `Cross`, `VertBranch`, `BranchHead`.
- **Set by the BFS only:** `BranchParent`, `BranchTail`, `Level`, `VertDepth`. Nothing in v1 reads them after the BFS, but the drawers read `Level`, so a tree drawn after the solver runs shows the original BFS depths.

## Cost

| Phase | Bound |
| --- | --- |
| BFS | O(n + m) on a list |
| One `splice` | O(stretch length + degrees of its ends) |
| Take and give | at most `n` passes, each walking every vertex once |
| Extension | at most `n` rounds |
| One `searchLine` | at most n² lines, each copying the tree (O(n + m)) for every move it tries |
| `noCycleForced` | O(n²) per pass, at most one pass per forced or dropped edge |
| `repair` | (lines the rotations reach) × (cross edges) × 2 moves, each a copy plus `extendMerged`; the shared `seen` set expands every shape once in total |

The copies in `searchLine` dominate the time on large graphs. Undoing moves instead of copying would remove them. Graphs with a cycle rarely reach `repair`; graphs with no cycle that `noCycleForced` can't prove pay for all of it (up to about 1 s at 30–40 vertices).

## Tests and data

- `v1_test.go`:
  - `TestV1CyclesAreValid`: 3000 graphs, n = 5–20, all three structures, half Hamiltonian and half random, random root. Runs `prune` then `repair`; every reported cycle is checked edge by edge against the graph, and `repair` must keep every cycle `prune` found.
  - `TestV1Cancelled`: an already cancelled `ctx` returns `context.Canceled`.
  - `TestFlip`: `flip` on a hand-built line, strict and loose.
- `repair_test.go`:
  - `TestV1EveryRoot`: 3000 seeded graphs (`creator.HamiltonianWith` / `RandomWith`), **every root** of every Hamiltonian one. V1 must find the cycle from all of them; `prune`'s misses alone are only logged (24 graphs).
  - `TestV1TugOfWar`: every root of `tugOfWar`.
  - `TestSwapTails`, `TestNoCycleForced`: the moves and the proof on hand-built graphs. `TestNoCycleForcedIsSound`: on 3000 random graphs, brute force agrees with every "no cycle".
  - `TestRepairCancelled`: an already cancelled `ctx` stops `repair`.
- `lib/structures/bfs/*_test.go`: branch labels, chains, cross edges, `FamilyOf`, edits and rotations.
- **Example dataset:** `docs/benchmark/branchPrune.jsonl` holds the hand-picked graphs used in the idea docs, in the bench's JSONL format and relabeled so the interesting root is vertex 0 (the bench always starts at vertex 0). Run it with:

  ```bash
  cd backend
  make run cmd ARGS="-graphs 0 -graph-output ../docs/benchmark/branchPrune.jsonl -csv-output ../docs/benchmark/branchPrune.csv -solvers held,brute,branch"
  ```

  `graph_type` in the CSV is the example's name. Expected answers: `branch` is `true` on all of them except `twoTriangles` (no cycle, proven by `noCycleForced`) and `petersen` (no cycle, every vertex has degree 3 so nothing is forced: the whole repair runs before answering `false`).
- **Root misses:** `rootMisses.jsonl` (12 graphs `prune` alone missed from some root) and `rootMissesDev.jsonl` (6 that `flip` alone still missed), each relabeled so the failing root is 0.
- **Benchmarks:** `v1Default` (seed 1, CLI defaults, 3000 graphs), `v1Sparse` (seed 2, n = 15–26, density 0.05–0.2, 2000 graphs) and `devScaling` (seed 42, n = 20–40, 150 graphs). Regenerate any of them with its seed, e.g. `-graphs 3000 -seed 1`.

## Implementation issues

Found while tracing the examples:

- **The walk can tug a stretch back and forth.** In `tugOfWar`, leaf 5 takes the stretch `1 … 11` from the branch of leaf 10, and then 10 takes it back, in every pass. `prune` reports a move each time and uses all `n` passes for nothing. The cap ends the loop, but which branch ends up with the stretch decides what the line looks like, and here `prune`'s line never closes. The walk has no memory of what it already moved. `repair` fixes the outcome (one `flip`), but the wasted passes remain.
- **`takeAt` keeps one neighbour per branch.** `av` maps each branch to the last neighbour seen in it, so `takeBetween` tries one candidate stretch per branch and skips the others.
- **First move wins.** Every move takes the first option that fits; nothing records alternatives to come back to.
- **Neighbour order matters.** On list graphs, neighbours come out of Go maps, so the same graph and root can fail or succeed between runs.

## What was tried

Each idea was built as a separate copy and run on the same 3000–6000 random graphs, with every cycle checked against the graph. Numbers are cycles found on Hamiltonian graphs.

| Idea | Result | Kept |
| --- | --- | --- |
| `rotateUnder`: one rotation at a stuck leaf, undone if no take follows | 48% → 74% (n = 5–20) | Yes |
| Closing search: rotate a full line's ends until they are adjacent | 75% → 89% (n = 5–20) | Yes |
| Extension search: rotate until an end touches a piece, hang it, repeat | 96% (n = 5–20), 92% (n = 5–44) | Yes |
| `cutForks`: cut every fork into plain pieces before the search | 96% → 99.7% (n = 5–20), 86% → 93.8% (n = 5–84) | Yes |
| `hangUnderRoot`: hang a piece under the root when the root is an end | 3744 → 3830 of 4000 (n = 5–84) | Yes |
| Leftovers of a moved stretch stay attached instead of detached | +1–3%, 1.5–4× slower, and the walk never ended without a cap | No |
| Join pieces end to end, or by fewest attachment options, before giving them | No change | No |
| At each fork keep the son with the most vertices | No change | No |
| `give` tries a piece reversed, from its tail | No change, up to 1% worse | No |
| Forced edges (a degree-2 vertex keeps both its edges) in every move | About 2800 → 1650 of 3000 (n = 5–84) | No |
| Keep up to 2, 4 or 8 lines per pair of ends in the search | No change, 15–25% slower | No |
| Highest-degree root | 3740 → 3855 of 4000 (lowest-degree root: 3674) | Not adopted |
| Retry from the next-highest-degree roots | 100% of 3600 graphs (n = 5–200) within 7 roots | Not adopted |

`repair`, measured from **every root** of every Hamiltonian graph (3000 seeded graphs per seed, n = 5–20), counting graphs missed from at least one root:

| Idea | Result | Kept |
| --- | --- | --- |
| `prune` alone | 17–29 graphs per seed | — |
| `flip` (strict) on the stuck line | fixes `tugOfWar` from root 0, not from 8 | Part of the next row |
| `flip` on every line the rotations reach | 17 → 11 graphs | Yes |
| Loose `flip` (`d` left as a piece) | 11 of the 12 left | Yes |
| `mergePieces`: join pieces that touch, then extend again | the last one; with the loose `flip`, 24 → 0 for seed (1, 2) and 0–2 per seed on 10 other seeds | Yes |
| Two `flip`s in a row | 1 of the 6 left | No |
| `swapTails`: a 2-opt through the root | the 6 left (all needed a stretch through the root); 0 misses on 25,480 Hamiltonian graphs (10 seeds) | Yes |
| `noCycleForced` before the moves | proves 1716 of 1799 small graphs with no cycle; median time with no cycle 16 ms → 0.8 ms (n = 20–40) | Yes |
| Only try moves near the ends or a piece | slowest 10% 2.0 s → 1.1 s, and loses 2 graphs | No |
| One `seen` set shared by every try | about 99% of the searched shapes were repeats; slowest graph with no cycle: timeout (3 s) → 1 s | Yes |
| Fewer allocations: one backing array per copied adjacency list, a failed move's copy reused for the next move, no slices in `lineEnds` or `shapeKey` | same answers on every graph; total time on `devScaling` 4.5 s → 2.6 s, `v1Sparse` 2.0 s → 1.2 s; slowest graph 3.4 s → 1.8 s | Yes |

Bugs found along the way:

- **`IsAncestorBranch` looped forever.** A fork that loses a son can keep an only son that still heads its own branch, and `PosaRotation` then reversed a stretch with two labels. `PosaRotation` now refuses a stretch whose vertices don't share one label.
- **The walk never ended once the tree was a cycle.** `rotateUnder` kept rotating a finished cycle and counted each rotation as a move. It now does nothing once the tree is a cycle.
- **A loose `flip`'s piece kept the line's branch label,** so `splice` took it for an ancestor of the line and refused to move it. The piece now gets a label of its own, like the ones `splice` leaves.

The full log is in git history: `git show 6e08ce0:docs/BranchPrunerV1.md`.
