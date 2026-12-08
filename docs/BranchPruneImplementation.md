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
FinalV1 (DebugV1: the same, with the stats and trace on)
├─ bfs.CreateBfsTree ─ assignBranches                      build the tree
├─ forcedEdges                                             PROVE "no cycle", or drop the unusable edges (dropEdges);
│                                                          every edge forced: the cycle (forcedCycle, setLine), done
├─ prune
│  ├─ loop, at most n passes:
│  │  ├─ walkBranches ─ takeAt (each vertex of each chain)  TAKE
│  │  │                 ├─ takeBetween ─ splice, give
│  │  │                 ├─ takeUnder ─ hangUnder ─ splice, give
│  │  │                 └─ rotateUnder ─ PosaRotation, takeUnder     ROTATE (a stuck leaf)
│  │  ├─ give(Detached) ─ giveBetween ─ giveInto (firstNextTo, splice)   GIVE
│  │  │                   └─ giveUnder
│  │  └─ stop when nothing moved or isCycle
│  └─ extendLine
│     ├─ cutForks, give
│     └─ until isCycle:
│        ├─ rotateLine(touch) on the vertex sequence                                ROTATE (the line's ends)
│        ├─ hangUnderRoot or hangUnder, give
│        └─ once all n vertices are on the line: closeLine (rotateLine until the ends close), then stop
└─ repair                                                  only when prune left no cycle
   ├─ mergePieces, extendMerged                            JOIN touching pieces, extend again
   ├─ noCycleForced                                        PROVE "no cycle" when degree-2 vertices allow it
   └─ for every line searchLine(tryEach) reaches, as it reaches it, every cross edge a ┄ c:
      ├─ flip(a, c) or swapTails(a, c), on a copy          TAKE inside a branch / SWAP the halves' tails
      └─ mergePieces, extendMerged(seen)                   keep the first copy that closes
```

## 1. Entry: `dispatcher.go`, `FinalV1`, `DebugV1`

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `GetSolver(version)` | user | Returns the `SolverFunc` for `version`; `""` gives `DEFAULT_VERSION` (`v1`). | The dispatcher pattern every solver follows, so the bench and future routes can choose a version by name. |
| `versions["v1"]`, `versions["debug_v1"]`, `withArgs(solve)` | user (`withArgs`: claude) | Unpack `(g graph.Graph, root uint32, errorOnDisjointed bool)` and call `FinalV1` or `DebugV1`. | `SolverFunc` takes `...any`; this keeps the versions typed. |
| `FinalV1(ctx, g, root, errorOnDisjointed)` | user | Builds the tree, runs `forcedEdges` (an early proven "no", the unusable edges dropped, or the whole cycle when every edge is forced), then `prune` and `repair` unless that already gave the cycle, and returns `isCycle`. | The typed entry point. `false` means "not found" (sometimes proven: see `noCycleForced`), not "none exists". |

| `DebugV1(ctx, g, root, errorOnDisjointed)` (`debugV1.go`) | claude | Turns the stats and the trace on for its own call (from `BRANCH_PRUNE_STATS` and `BRANCH_PRUNE_TRACE`), runs `FinalV1`, prints the stats line and turns both off again. | The benchmark version (the CLI's `branchDebug`, used by `tools/scripts/branchStats.sh`). `FinalV1` never counts nor traces whatever the environment says; the checks stay in the code as one boolean test each, so both versions run the same search. Not for concurrent use: the counters are shared. |

`FinalV1` asks the BFS for at least 2 edges per vertex (`req = 1`), so a vertex with one edge or none stops the run with an error, as in brute force. The graph is read through the `Graph` interface and is not converted to a bitmap.

## 2. Build the tree: `bfs.CreateBfsTree`

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `CreateBfsTree(g, root, req, errorOnDisjointed)` | user | A BFS from `root`. An unvisited neighbour becomes a son; a visited one that is not the parent becomes a cross edge. Fills `Level` and `VertDepth`. | The tree is the starting shape: a cycle through the root shows up in it as two branches going down from the root. |
| `assignBranches(v)` | claude | After `v` is dequeued, an only son keeps `v`'s branch; with several sons, each one starts a new branch. | Moves work on branches. A branch is a run of vertices with no forks in it, the pieces the take and give moves cut and join. |

Cost: one read of each vertex's neighbours. O(n + m) on a list, O(n²/64) on a bitmap, O(n²) on a matrix.

## 3. Take, give and rotate a stuck leaf: `prune` (`v1.go`)

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `prune(ctx, b, root)` | claude | Repeats `walkBranches` + `give(Detached())` until nothing moves or the tree is a cycle, at most `n` passes, then calls `extendLine`. Each pass starts a fresh `taken` count (see `takeable`). Checks `ctx` on every pass. | The main loop. The cap is needed: branches take from each other, and two of them can pass the same stretch back and forth forever (see [the tug of war](BranchPruneIdea.md#tug-of-war)). |
| `walkBranches(b, root, taken)` | user | For each son of `root` that still hangs there, walks its chain and calls `takeAt` on every vertex; at a fork it recurses into the fork's sons. | Visits every branch once per pass. It walks over a copy of `Sons`, because takes change them. |
| `takeAt(b, v, &cur, taken)` | user | Collects `v`'s neighbours in other branches. Tries, in order: insert above `v` (between its parent and `v`), insert below `v` (between `v` and its son), and, for a leaf, take under it or rotate. | Puts the three take moves at one vertex. After inserting above `v` it sets `cur` to the parent, so the walk passes over the inserted stretch too (the design's *rescan*). |
| `takeBetween(b, av, mr, famVert, taken)` | user | `famVert` is `v`'s parent or son. It looks for a branch B where `famVert` has a neighbour `f` and `v` has a neighbour `a`; the stretch of B between them goes between `famVert` and `v`, oriented so each end sits next to its neighbour, unless `takeable` refuses it. Gives back what was left. | Cases 2 and 3 of the design: insert a stretch of another branch into an edge of this one. |
| `takeUnder(b, v, taken)` | user | `v` is a leaf: for each neighbour `a` in another branch, hangs a stretch from `a` under `v` (`hangUnder`), unless `takeable` refuses it. Gives back what was left. | Case 1: extend the end of a branch. |
| `takeable(b, taken, a, c)` | claude | The stretch between `a` and `c` when at least one of its vertices was taken fewer than `MAX_TAKES` (3) times this pass; `markTaken` counts a take on every vertex of the stretch. | Bounds the walk: every take counts one more on a vertex below the cap, so a pass makes at most 3n takes instead of up to n². Also limits the tug of war to 3 trips per pass. |
| `hangEnd(b, a)` | claude | The far end of the stretch `hangUnder` moves from `a`. | Lets `takeUnder` check the same stretch `splice` will move. |
| `hangUnder(b, v, a)` | user | Moves under leaf `v` the stretch from `a` down to its tail when `a` has sons, or from `a` up to its branch's head when `a` is a leaf. | One helper for "hang what `a` drags along under `v`". The take, the extension and the rotation search all use it. |
| `rotateUnder(b, v, taken)` | claude | `v` is a stuck leaf: tries a Pósa rotation on each vertex above it that it is adjacent to, then `takeUnder` at the new end. Rotates back if that doesn't help. Does nothing once the tree is a cycle. | The "rotate when there is no other option" step, done locally during the walk. Without it the hit rate is the same, but runs are 10–40% slower, because more work falls on the rotation search. |
| `splice(bt, target, source)` | user | The single primitive every move is built from. It cuts out the stretch `source.Start … source.End` (in either direction), turns what hung below it into detached pieces, and links the stretch between `target.Start` and its son `target.End`, or under `target.Start` when both are the same leaf. The old tree edge becomes a cross edge. | Every take and give is "move a stretch next to two vertices it is adjacent to". It refuses when the stretch contains an ancestor of `target.Start` (`IsAncestorBranch`), which would create a loop. |
| `give(bt, pieces)` | user | A stack of piece tops. For each top it tries `giveBetween`, then `giveUnder`, and pushes whatever that move left behind. A piece that fits nowhere stays detached. | The second step of the idea: vertices a take left behind go to some other branch. |
| `giveBetween(bt, top)` | user | For each attached vertex `x` the top touches, tries `giveInto` on the edge to `x`'s parent, then to its son. | Same as the take between, seen from the piece. |
| `giveInto(bt, target, top, y)` | user | Splices the piece's stretch from `top` down to its first vertex adjacent to `y` (`firstNextTo`) into `target`, that vertex next to `y`. | One body for both sides of `giveBetween`. |
| `firstNextTo(bt, top, f)` | claude | The first vertex in the chain from `top` adjacent to `f`. | The far end of the stretch. |
| `giveUnder(bt, top)` | user | Hangs the piece under an attached leaf that its top touches. | The fallback when no edge of the tree fits the piece. |
| `isCycle(b, root)` | claude | `lineEnds` + every vertex covered + adjacent ends. | The stopping test for every loop. |
| `stats.go`: `runStats`, `recordPrune`, `lineOrder`, `printStats`, `trace` | claude | Only on in `DebugV1`. With `BRANCH_PRUNE_STATS` set, counts what it does (passes, takes, lines searched, `repair`'s lines and tries, copies and repeated lines, plus a log of every pass, search and applied move) and prints it as one JSON line to stderr when `V1` returns, with the line and pieces `prune` left. With `BRANCH_PRUNE_TRACE` set, `trace` logs each step as `V1` reaches it, with the heap in use, so a killed run still shows where it was. Counts only: timing stays in `ExecuteSolver`, and the trace's clock is the log package's. | Shows where the work goes on large graphs (`tools/scripts/branchStats.sh` collects it per graph). The counters are package-level, so it's off by default and not for concurrent use. |

## 4. Extend and close the line: `extendLine` (`extend.go`)

When take and give stop, the tree may still have forks, pieces, or a full line whose ends don't meet. This phase is Pósa's rotation–extension method run over the tree.

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `extendLine(ctx, b, root, seen)` | user | `cutForks`, `give`, then repeats: if every vertex is on the line, search for closing ends and stop; otherwise search for an end that touches a piece, hang the piece there (`hangUnderRoot` if that end is the root, `hangUnder` otherwise) and `give` the rest. | Each round adds at least one vertex, so at most `n` rounds. |
| `cutForks(b, root)` | user | The root keeps its first two sons; every other vertex with more than one son loses all of them. Pieces get the same treatment. | Rotations only work on a line. After this the tree is a line through the root and every piece is a plain chain. Raised the hit rate from 96% to 99.7% (n = 5–20). |
| `lineEnds(b, root)` | claude | The two ends of the line and its vertex count, or `ok = false` if the tree is not a line. With one son, the root is an end. | Used by `isCycle` and by every search step. |
| `searchLine(ctx, b, root, goal, seen)` | claude | Breadth-first search over the lines one move apart (`nextLines`) until `goal(ends)` holds, and keeps that line. Each pair of ends is visited once (at most n² lines). Each half of the line gets its own branch label first, so rotations run along a whole half. With a `seen` set it also skips shapes earlier searches visited; `prune` passes `nil`. Checks `ctx` on every line. | One rotation is rarely enough. `seen` keeps `repair` affordable: its searches overlap about 99%. |
| `shapeHash(key, b)` | claude | A 64-bit `maphash` of the tree's `Parent` array, with `key` as a reused byte buffer. | The `seen` key: the parents fix the line and every piece. 8 bytes per shape instead of 4n. |
| `rotateLine(ctx, b, root, touch, seen)` | claude | `searchLine` run on the line's vertex sequence instead of on tree copies, with one of two goals: an end next to a vertex off the line (`touch`), or ends adjacent to each other. A Pósa rotation at end p_k on pivot p_i gives p_0 … p_i p_k … p_i+1, the same lines `PosaRotation`, `hangUnder` and `splitAt` reach, so the new pair of ends is known before the line is built: a repeated pair costs no copy. The pairs already seen are one bit each (n² bits). Same breadth-first order, same one-line-per-pair-of-ends rule; the `seen` key also holds the pieces' parents, since the extension depends on their shape. Only the line that reaches the goal becomes a tree again (`setLine`). A line's `seen` key is the XOR of its edges' hashes (`edgeHash`) with the pieces' shape: a rotation swaps exactly one edge, so a new line's key costs O(1) and is checked before the line is built; a line, once expanded, lends its buffer to the next one built (`rotated` writes the kept part and the reversed part in one pass). | The touch and closing searches were most of the time on large graphs: 75–85% of their tree copies were dropped right away for a repeated pair of ends, `Attached` walked to the root on every goal check, and the garbage collector took about as much CPU as the solver. A sequence is one `[]uint32`, which it doesn't scan. |
| `closeLine(ctx, b, root, seen)` | claude | `rotateLine` until the ends are adjacent, for a line that holds every vertex. | |
| `edgeHash(u, v)`, `rotated(next, cur, end, i)`, `markSeen(seen, h)`, `setLine(b, root, seq)` | claude | The hash of an edge, either way round (a splitmix64 finalizer), so a line's key doesn't depend on its direction; the line one rotation from `cur`, written into `next`; adding a key to `seen`, which is emptied first once it holds `SEEN_CAP` (2²⁵) keys; and the tree made from a sequence that holds the attached vertices (the root's sons lead to its first and last vertices; the pieces stay). | `rotateLine`. `SEEN_CAP` bounds `seen` at about 1.5 GB; no graph FHCP finishes in 30 s gets near it (at most about 20.6M keys). |
| `nextLines(b, root)` | claude | From each end `e` and each neighbour `a` of `e`: `splitAt` if `e` is the root, otherwise `PosaRotation(e, a)` and `hangUnder(e, a)`, each on a copy. A move that fails leaves its copy untouched, so the next move reuses it. | The moves of the search: a rotation inside one half, a rotation across the root (`hangUnder` takes the other half's stretch from `a` on), and a split at the root. |
| `splitAt(b, root, x)` | user | The root has one son and is adjacent to `x` further down the line: `x` and what hangs below it become the root's second son. | A Pósa rotation at the root end. Without it the root can never stop being an end. |
| `hangUnderRoot(b, root, x)` | claude | Makes `x` the root's second son (`Hang`) and gives each son a fresh branch label. If `x` was inside a piece, the part above it stays a piece. | Used by `splitAt`, and by the extension when the root end touches a piece. A root with two edges stays an end forever without it; adding it removed about a third of the failures with a random root. |
| `closes(b, e1, e2)` | claude | The ends are adjacent. | The `goal` of the closing search. |
| `pieceNextTo(b, e1, e2)` | claude | An end and a detached vertex next to it. | The `goal` of the extension search, and how `extendLine` finds where to hang the piece. |

## 5. When the line won't close: `repair` (`repair.go`)

`prune` can end on a line that rotations can't close, or with pieces no end reaches. It's greedy, so it can lock in edges the cycle doesn't use (see [the tug of war](BranchPruneIdea.md#tug-of-war)), and which ones depends on the root. `repair` runs only then.

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `repair(ctx, b, root)` | claude | Joins touching pieces and extends again. If the line still doesn't close and `noCycleForced` can't rule a cycle out, it tries `flip` and `swapTails` on each cross edge of every line the rotations reach, as the search hands it over (no line is kept after its tries), on a copy that then runs `mergePieces` and `extendMerged`. One `seen` set is shared by every try. Keeps the first copy that closes. Checks `ctx` before every try. | A rotation swaps one edge and always moves an end. These moves swap two edges anywhere on the line, undoing what the greedy walk locked in. |
| `flip(bt, a, c)` (`v1.go`) | user | The take inside one branch: `a → b → … → c → d` with `a ┄ c` becomes `a → c → … → b`. If `b ┄ d`, `d` and its tail hang from `b`; otherwise they become a piece with its own label. Built from `Cut`, `PosaRotation(c, a)` and `Link`. | A 2-opt move that keeps both ends, which rotations can't do. It fixed `tugOfWar` from roots 0 and 8. |
| `swapTails(bt, u, q)` | claude | `u` (son of `p`) in one half of the line touches `q` (father of `w`) in the other: `u` and its tail hang from `q`, and `w` and its tail from `p`. If `p` isn't adjacent to `w`, `w`'s tail becomes a piece. | It reverses the stretch from `p` to `q` **through the root**, which `flip` can't. |
| `halfOf(bt, v)` | claude | The root's son whose half holds `v`, if the way up is one chain. | `swapTails` only swaps between the two halves of a line. |
| `mergePieces(bt)` / `joinPieces(bt, cp, cq)` | claude | Joins two pieces into one when an end of one touches an end of the other, turning either around; repeats until no two touch. Each round reads every piece's chain once and tests the pairs on those chains, in the same order as before. | `give` only attaches a piece to the tree, never to another piece. A run of degree-2 vertices can end up as two pieces that only fit the line together. |
| `pieceChain(bt, top)` | claude | The vertices of a piece, top to tail, or `nil` if it forks. | `joinPieces` |
| `extendMerged(ctx, b, root, seen)` | claude | `extendLine`, then `mergePieces`, again while that joins something (at most `n` rounds). | Extending can leave pieces that only then touch each other. |
| `forcedEdges(b)` | claude | A vertex with 2 edges left uses both; one with 2 forced edges drops the rest; the edge joining the two ends of a forced path shorter than `n` is dropped (it would close a short cycle). A worklist runs the rules until nothing changes, on adjacency lists. Returns the forced edges, the unusable ones, and `ok = false` when a vertex is left with fewer than 2 edges, gets more than 2 forced, or the forced edges close a cycle shorter than `n`. | Computed once in `V1` and kept on `BfsTree.Forced`. The only part that **proves** a "no", and it never rejects a Hamiltonian graph. On FHCP's dense graphs it fixes the whole cycle. |
| `noCycleForced(b)` | claude | `forcedEdges`' "no cycle". | `repair` checks it again after `prune` moved things. It proves 95% of the small random graphs with no cycle, so most of them skip the repair moves. |
| `dropEdges(b, unusable)`, `forcedCycle(forced, root)` | claude | Take the unusable edges out of the tree (a tree edge is cut first, leaving a piece); and the cycle the forced edges make when every vertex has two. | `V1` |

## 6. Tree helpers (`lib/structures/bfs`)

Read helpers, in `tree.go`:

| Function | Credit | What it does | Used by |
| --- | --- | --- | --- |
| `ChainFrom(&v)` | user | Iterator over `v` and its only sons. It leaves `v` at the last vertex, and if the caller moves `v`, the walk continues from there. | `walkBranches` (the rescan relies on it) |
| `OtherBranchNeighbours(v)` | user | `v`'s neighbours in other branches, through tree and cross edges. | `takeAt`, `takeBetween`, `takeUnder` |
| `FamilyOf(v)` | user | `v`'s parent and son inside its own branch. | `takeAt`, `giveBetween` |
| `SonsOf`, `Branches` | user | Checked access. | `walkBranches` |
| `NewBranch(head)` | claude | A fresh branch label. | Pieces, rotations, `hangUnderRoot`, `searchLine` |
| `Copy()` / `cloneAll` | claude | A copy in O(n). Each list field goes into one backing array, except `Cross`, whose lists are shared until `AddCross` or `DelCross` replaces one (they never write in a list), and `Level`, which is only written while building. | `nextLines` and `repair`: each candidate move runs on a copy |

Edit helpers, in `edit.go` (all claude except `IsAncestorBranch`):

| Function | What it does |
| --- | --- |
| `Link(p, s)` | `s` becomes the only son of `p`; their cross edge becomes a tree edge. |
| `Hang(p, s)` | `s` becomes one more son of `p`, keeping the others. Used where `p` can be the root. |
| `Cut(v)` | Detaches `v` from its parent; the edge becomes a cross edge and `v` tops a piece. |
| `AddCross`, `DelCross` | Add or remove a cross edge on both ends, by replacing the two lists, so copies can share them. |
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
| Take and give | at most `n` passes; a pass makes at most 3n takes (`MAX_TAKES`), each a `splice` O(n) plus a `give` O(Δ·n²): O(Δ·n⁴) in total, below the extension |
| Extension | at most `n` rounds |
| One `searchLine` | at most n² lines, each copying the tree (O(n + m)) for every move it tries; `rotateLine`: at most n² lines, each O(n + 2Δ) plus an O(n) copy per new pair of ends |
| `forcedEdges` | O(m·Δ): each edge is forced or dropped once, each time an O(Δ) list update |
| `repair` | (lines the rotations reach) × (cross edges) × 2 moves, each a copy plus `extendMerged`; the shared `seen` set expands every shape once in total, until it reaches `SEEN_CAP` and is emptied |

Tree copies dominate the time on large graphs; undoing moves instead of copying would remove them. Graphs with a cycle rarely reach `repair`. Graphs with no cycle that `noCycleForced` can't prove pay for all of it: up to about 1.5 s at 30–40 vertices.

## Tests and data

- `v1_test.go`:
  - `TestV1CyclesAreValid`: 3000 graphs, n = 5–20, all three structures, half Hamiltonian and half random, random root. Runs `prune` then `repair`; every reported cycle is checked edge by edge against the graph, and `repair` must keep every cycle `prune` found.
  - `TestV1Cancelled`: an already cancelled `ctx` returns `context.Canceled`, from both versions.
  - `TestV1Versions`: `DebugV1` gives `FinalV1`'s answers on 1000 test graphs from random roots; with `BRANCH_PRUNE_STATS` on, `DebugV1` records its run and `FinalV1` records nothing.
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

- **The walk can tug a stretch back and forth.** In `tugOfWar`, leaf 5 takes the stretch `1 … 11` from the branch of leaf 10, and then 10 takes it back, in every pass. `prune` reports a move each time and uses all `n` passes for nothing. The cap ends the loop, but which branch ends up with the stretch decides what the line looks like, and here `prune`'s line never closes. The walk only remembers how many times a pass took each vertex (`MAX_TAKES`), so the stretch still moves up to 3 times per pass. `repair` fixes the outcome (one `flip`), but the wasted passes remain.
- **`takeBetween` tries one stretch per branch.** It uses `v`'s last neighbour in each branch and skips the others.
- **First move wins.** Every move takes the first option that fits; nothing records alternatives to come back to.
- **Neighbour order matters.** On list graphs, neighbours come out of Go maps, so the same graph and root can fail or succeed between runs.
- **`seen` grows without bound.** `repair` shares one `seen` set with every try and never removes from it, so it holds every shape the searches went through. On FHCP's `graph19` (170 vertices, no cycle found), the full `Parent` keys (4n bytes each) grew about 25 MB/s and passed 5 GiB in 215 s; 92% of the heap was the `seen` insert. The keys are now 64-bit hashes: same graph, about 1.3 MB/s, 650 MB at 8 min. Since then `seen` is a `map[uint64]struct{}`, and `markSeen` empties it once it holds `SEEN_CAP` (2²⁵) keys, about 1.5 GB of map; the Go heap around it still peaks at 2.5–3.8 GB on 120 s runs. Emptying it only means some shapes get searched again.
- **A hash collision can skip a shape.** Two shapes with the same hash look already seen (in `rotateLine` the key is an XOR of edge hashes, with the same odds), so the second is never expanded. That can only cost a cycle (a `false` that should be `true`), never report a wrong one: every `true` comes from `isCycle` on the real tree. With N shapes the chance of any collision is about N² / 2^65, roughly 1 in 10 million at N = 10^6. The seed changes per run, so a miss caused by one would not repeat.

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
| Fewer allocations (copies, failed moves, chain walks, `takeAt`'s map) | same answers; `devScaling` total 4.5 s → 2.0 s, slowest graph 3.4 s → 1.4 s | Yes |
| `seen` keys as 64-bit hashes instead of the `Parent` bytes | same answers on all 5177 graphs of `docs/benchmark`; memory on FHCP `graph19` 25 MB/s → 1.3 MB/s | Yes |
| `MAX_TAKES`: a pass may take each vertex at most K times | K = 1: `prune` alone misses 24 → 21 graphs from some root, but V1 misses 1 (graph 2478 from root 18). K = 2: 23, V1 still misses 1. K = 3: 24 and 0, the same as before; same answers on all 5177 `docs/benchmark` graphs at the same speed; the 30 smallest FHCP graphs: same 26 solved, total 47.3 s → 30.1 s, slowest 25.3 s → 9.1 s (5 graphs got 2–4× slower; graph15 and graph18 got 3–4× faster) | K = 3 |
| `repair` tries the moves on each line as the search reaches it instead of collecting them all first, and copies share the `Cross` lists (O(n) copies) | same answers on all 8227 graphs of `docs/benchmark` and a generated set of 3000 more. FHCP up to 1000 vertices (171 graphs, 30 s): found 87 → 97, killed above 4 GB 25 → 0, peak memory 4.3 GB → 2.3 GB (median 238 → 89 MB), solved ones 529 s → 431 s in total. Collecting had kept 45–62k tree copies (3–4 GB) before the first try; dense graphs died at about 4000 queued lines, at ~1 MB of `Cross` each | Yes |
| `closeLine`: the closing search on the vertex sequence instead of tree copies | same answers on all 8227 graphs, 20–35% faster on the larger sets. FHCP: graph30 8.8 s → 0.4 s; graph51 and graph171 timed out at 30 s, now found in 1.2 s and 2.2 s; tree copies 600k–1.5M → 200–23k. Measured first: in the timeouts the garbage collector took about as much CPU as the solver, `nextLines` ~80% of the solver and `Copy` 35–60%, and every win of `repair` was one `flip` on the line `prune` left followed by a closing search 18–202 rotations deep | Yes |
| `rotateLine`: the touch search on the vertex sequence too, and the pairs of ends seen as a bit set instead of a map | same answers on all 8227 graphs, 2.7 s → 1.15 s in total. FHCP prune timeouts (30 s, run one at a time): graph79 found in 6.3 s, graph84 9.7 s, graph90 4.7 s, graph201 3.7 s; graph188 (1123 vertices) still times out with the touch searches at ~130k lines/s and up to 187k lines per extension. Full FHCP up to 2000 vertices (338 graphs, 30 s): found 195 → 223, prune timeouts 41 → 5, solved ones 845 s → 305 s for the 193 both found. Not the same answers everywhere: the sequence keeps each vertex's neighbours in one order, while the tree's `Cross` lists get reordered by every rotation, so a search can stop on a different line of the same depth. graph28 and graph49 took a different path through `prune` and timed out in `repair`. Measured first: in v4 every prune timeout was in a touch search, with `nextLines` 45% of the CPU (`DelCross`'s copies 25%) and the garbage collector 39%; with the sequence alone, map lookups on the pairs of ends were 50% | Yes |
| Forced edges computed once before `prune` (`forcedEdges`): an early proven "no", the unusable edges dropped, and the cycle itself when every edge is forced | same answers on all 8227 graphs, 1.15 s → 0.81 s. FHCP: the 5 graphs still timing out in `prune` (dense, average degree ~411 of n ~823, with a few degree-2 vertices) are found in 0.3–1.3 s: their forced edges fix every vertex. Confirmed by a full FHCP run (338 graphs up to 2000 vertices, 30 s): 223 → 228 found, none lost. Measured first with the same rules in a script: the graphs `prune` misses have a third of their vertices of degree 2 and every vertex has a forced edge; the repair timeouts have none | Yes |
| No move drops a forced edge: `splice`, `flip`, `rotateUnder`, `swapTails`, `nextLines`, `rotateLine`'s pivots and touches, and `cutForks` keeping forced sons | 8 of 8227 graphs lost, none gained; turning off any single check recovers only some of them (2–6 of 8). On the 28 FHCP misses: none found, and with `breakLine` the lines end shorter (22% of the vertices instead of 40%). Never dropping a forced edge also forbids the detours that lead to a cycle | No |
| `breakLine`: prune's repeat when the line can't grow | same answers on all 8227 graphs. On 28 FHCP misses and 14 repair timeouts (30 s): none found yet. It runs (15–38 kept breaks per graph), but stops with 22–47% of the vertices on the line and 120+ pieces: no single cut followed by an extension makes the line longer. Full FHCP run (338 graphs, 30 s): it breaks on 85 graphs (2626 kept of 57787 tries) and finds none of them; it only changes where `repair` starts, so 13 repair timeouts finish as misses and 4 misses become timeouts, and on graph247 (degree 6.9) it uses all 30 s inside prune | No: removed, it found nothing and only cost time |
| `rotateLine` keys by XOR of edge hashes, updated per rotation in O(1) and checked before the line is built; lines built in one pass into recycled buffers; `seen` as `map[uint64]struct{}` | full FHCP run (338 graphs, 30 s, `breakLine` removed at the same time): same answers and same `searched` counts on every graph the run before finished without using `breakLine`. The 227 graphs both runs found: 416 s → 270 s. Measured first (merged CPU profile of the 73 timeouts of the run before): `rotateLine` 74% cumulative, of which rehashing the whole line for every new line (`seqHash`) 26%, `slices.Clone` 11%, and allocation plus garbage collection another 15–20% | Yes |
| `mergePieces` reads each piece's chain once per round instead of once per pair tested | same answers and same `searched` counts on all 338 FHCP graphs as the run before; 23 repair timeouts now finish as misses within 30 s. Measured first: `mergePieces`/`joinPieces`/`pieceChain` were 8.5% of the timeouts' CPU, O(P²·n) per round | Yes |
| `seen` off, or marking a line when it's expanded instead of when it's queued (the 47 FHCP misses, 120 s) | none found either way. `seen` prunes 45% of the misses' new lines, but nothing it skipped would have led to a cycle | No |
| `SEEN_CAP`: empty `seen` once it holds 2²⁵ keys | same answers and same `searched` counts on all 277 FHCP graphs the run before finished; 2 timeouts reached the cap. Lets long runs go on instead of being killed at 4 GB (before: killed at about 65 s on the small full-line timeouts) | Yes |
| Repair rounds: once every move was tried, try them again on the full lines those moves made | 19 small full-line timeouts, 120 s, with `SEEN_CAP`: graph28 and graph40 found (54 s, 111 s), both still in round 1, only because it had more time. No graph reached round 2; the full lines kept for it piled up to 600–91k per graph | No |
| Move cap: try K moves on each line, go on to the next line, come back to the lines left K at a time (every move still tried) | the 155 graphs that reach repair's moves, 30 s. K = 8: 45 found in repair instead of 47 (lost graph34, graph49, graph190); K = 32: 45 (gained graph28, lost graph34, graph49, graph277). Where the closing move sits on its line varies too much: no move order (near the ends, short gap between `a` and `c`) predicted it either | No |
| At a fork, cut only the shorter sons: a fork keeps the son with the longest chain below it, the root its two longest | full FHCP, 30 s: 230 → 233 found, none lost. The 3 gained (graph293, graph325, graph327, all ~1800–1950 vertices) were full lines that closed in `prune` on a different line, not shorter lines fixed: on the misses the line `prune` leaves grows from 29% to 32% of the vertices, on the timeouts from 66% to 68%. Graphs that close at the end of `prune` got slower (183 graphs, 146 s → 220 s) | No |
| Prototype (script): Pósa rotation–extension over forced units, every maximal forced path one unit, rotations cutting only free edges | stalls on the misses: half of the pivots are blocked because the edge they'd cut is forced. Adding a path+cycle move (cut on the pivot's other side, then rejoin the cycle at an end of the path) grows the line 5–30% further in plain mode, but every run still stalls | No |

### Where the FHCP failures stand

The last full FHCP run (338 graphs up to 2000 vertices, 30 s): 230 found, 47 misses (finished without a cycle; every FHCP graph has one), 61 timeouts in `repair`. Peak memory 1.3 GB on the found ones, 3.1 GB on the timeouts.

- **Misses (47): the line never holds every vertex.**
  - The line `prune` leaves covers 31% of the vertices (median), and no repair move ever gets it past 49% (median; 97% at best).
  - No miss reaches a full line, so the closing step never runs. `repair` ends after 9–30 lines (9–12 on most), because the rotations reach few lines.
  - These graphs have about a third of their vertices of degree 2, and every other vertex has a forced edge.
  - What separates them is the line itself. Every miss's line has vertices inside it that use two free edges while their forced partner is left off the line (median 35 per graph, 12% of the line). That partner, a degree-2 vertex, can then only join the line between its two neighbours, which are already taken.
  - No graph that `repair` closed has such a vertex, and 49 of the 61 timeouts have none (the other 12 have 1–2).
  - Every stranded partner sits in a piece or at an end of the line, never inside it. Rotations only change the ends, so they can't free them.
  - Never dropping a forced edge at all was tried and lost graphs (see above). What's left is to free these vertices on purpose, e.g. a move that cuts the line at such a vertex and hangs its forced partner there, or a check that only refuses making a vertex inner while its degree-2 partner is off the line.
- **Timeouts with a short line (37).** Graphs with high-degree hubs. The cut at the end of `prune` leaves hundreds of pieces (e.g. graph338: 469 of 2000 vertices on the line, 180 pieces after joining). Cutting fewer forks didn't make the lines much longer (see above).
- **Timeouts with a full line (24).**
  - 19 have at most 700 vertices. `repair` runs out of time trying every move on every line; with 120 s, 2 of them closed.
  - The other 5 have 1600–1960 vertices, and each move costs about 1 s of `closeLine`.

Bugs found along the way:

- **`IsAncestorBranch` looped forever.** A fork that loses a son can keep an only son that still heads its own branch, and `PosaRotation` then reversed a stretch with two labels. `PosaRotation` now refuses a stretch whose vertices don't share one label.
- **The walk never ended once the tree was a cycle.** `rotateUnder` kept rotating a finished cycle and counted each rotation as a move. It now does nothing once the tree is a cycle.
- **A loose `flip`'s piece kept the line's branch label,** so `splice` took it for an ancestor of the line and refused to move it. The piece now gets a label of its own, like the ones `splice` leaves.

The full log is in git history: `git show 6e08ce0:docs/BranchPrunerV1.md`.

## Assessment

An overall reading of the approach, from what the tests and benchmarks above measured.

### What kind of algorithm it is

Branch & prune is a **constructive heuristic followed by local search**:

1. **Constraint propagation** (`forcedEdges`): the degree-2 rules fix the edges every cycle must use and drop the ones none can use. It's the reduction step of exact solvers, applied once.
2. **Construction** (`prune`): the BFS tree is turned into one line through the root by moving stretches between branches (take) and hanging the leftovers back (give). This is the part specific to this design.
3. **Rotation–extension** (`extendLine`): Pósa's method. The line's ends are rotated until one touches a vertex off the line, which is then added, and finally until the ends are adjacent.
4. **Local search** (`repair`): 2-opt moves (`flip` inside a half, `swapTails` through the root) on every line the rotations reach, each followed by a new extension.

Each piece is close to a known technique. What's original is the order and the medium: the moves run on a tree whose branches and pieces carry state, and `prune` builds the line with tree moves instead of path moves.

### Complexity: polynomial, hence incomplete

Every phase has a polynomial bound (see [Cost](#cost)):
- `prune`: O(Δ·n⁴);
- one line search: at most n² lines;
- the extension: at most n searches, about O(n⁴);
- `repair`: (lines reached, ≤ n²) × (cross edges, 2m) × 2 moves × one `extendMerged` each, about O(m·n⁷) as a bound.

So the whole algorithm runs in polynomial time. It's a high-degree polynomial, which is why time, not memory, is what runs out on large graphs once the searches were made cheap.

Hamiltonian cycle is NP-complete, so a polynomial algorithm that is always right would prove P = NP. The consequences:

- **"Yes" is always right.** Every `true` comes from `isCycle` on the real tree, and the tests check every cycle edge by edge against the graph.
- **"No" is only right when it's proven.** `noCycleForced` and `forcedEdges` prove it (95% of the small random graphs with no cycle). Every other `false` means "not found", and some Hamiltonian graphs will always end there.
- **What's worth measuring:** which families of graphs it solves, how fast, and why it misses on the others. "Does it solve everything" isn't a reachable target for this or any polynomial method.

### Where it works

- **Small random graphs:** 0 misses from **every** root on 25,480 Hamiltonian graphs (n = 5–20, 10 seeds), with `repair` closing the few lines `prune` leaves open.
- **Dense graphs:** when most vertices have high degree, the line closes in `prune` or after a few moves. When there are degree-2 vertices, `forcedEdges` often fixes the whole cycle on its own.
- **FHCP** (graphs built to be hard for heuristics, up to 2000 vertices, 30 s each): 230 of 338. Most are found in 1–2 s; the slowest found ones are large graphs whose closing search runs long.

### Where it fails, and why

1. **Greedy commitments it can't take back.**
   - `prune` takes the first move that fits (first move wins, and neighbour order matters).
   - Rotations only change the line next to its ends: each swaps one edge at an end. An edge locked in deep inside the line stays there unless a `repair` move happens to cut it.
   - This is the root of both the misses and the full-line timeouts.
2. **Constraints it knows but doesn't use while building.**
   - `forcedEdges` knows which edges every cycle must use, but `prune` and the extension only use that to drop edges.
   - On sparse graphs with many degree-2 vertices, the line runs through the neighbour of a degree-2 vertex using two other edges. That vertex can then never join the line.
   - Every FHCP miss has such vertices (median 35 per graph, 12% of the line), and the graphs it solves have none. It's a defect we can measure and target, not just "hard graphs".
   - Forbidding every forced edge from being dropped was too blunt: it lost graphs, because some cycles need temporary detours through free edges.
3. **Repair's search: everything, in a fixed order.**
   - `repair` tries every move on every line it reaches. When a line can close, a closing move is usually among the first few tried. When none can, every move is paid for.
   - No cheap signal predicts which move closes. Neither nearness to the ends nor the gap between `a` and `c` did, and a cap per line lost as many graphs as it gained.
   - So on full lines that don't close, time grows with lines × moves × one search per move.
4. **Pieces the rotations can't reach.**
   - On graphs with high-degree hubs, the cut at the end of `prune` leaves hundreds of pieces.
   - Cutting fewer forks barely changed the lines' length. The problem is that no rotation of the ends reaches those pieces, not how many there are.
5. **One root, one line.**
   - Each run builds one line from one root, and everything after it refines that line.
   - Different lines succeed where the first fails:
     - retrying from other roots solved 100% of 3600 small graphs within 7 roots;
     - a different cut at the end of `prune` closed 3 large FHCP graphs straight away that `repair` couldn't close in 30 s.

### How the work on it went

- **Measuring first paid off every time.** CPU profiles found the hotspots: hashing whole lines, copying trees, chain rebuilds. The per-run stats separated the failures into groups with different causes. Every speed change was checked for identical answers before it was kept.
- **Tuning repair's search didn't.** More time, extra rounds, the order of moves, a cap per line, and how lines are remembered (`seen`) changed almost nothing. The misses never fail in that search: they never get a full line to search on.
- **Lesson:** look at why a failing graph fails (what its line looks like) before changing how hard the algorithm searches.

### Directions, most promising first

1. **Use the forced edges while building the line.** Either refuse only the move that leaves a degree-2 vertex stranded, or add a repair move that cuts the line at a stranding vertex and hangs its forced partner there. The test is whether the misses then reach a full line at all.
2. **Many lines instead of more moves on one.** Restarts from other roots, or other cuts at the end of `prune`, under the same time budget. Both kinds of diversity paid off where more search didn't.
3. **More proofs of "no".** Cheap necessary conditions widen the set of `false` answers that are certain:
   - a Hamiltonian graph is 2-connected, so an articulation point rules a cycle out;
   - a bipartite graph needs both sides the same size.
   
   Each is O(n + m), and each one that holds skips the whole `repair`, which is what graphs with no cycle pay for today.
4. **A realistic target for FHCP.** To our knowledge, the strongest published results on it come from TSP solvers (Concorde, LKH) run on a TSP reformulation, and from heuristics written for it. A simple constructive method that solves most of it fast, and can say why it misses the rest, is a result worth stating on its own terms.
