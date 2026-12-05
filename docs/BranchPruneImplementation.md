# Branch & Prune v1: implementation

How v1 is built: every function a run calls, in the order it calls them, and why each one is there. For the idea behind it, see [BranchPruneIdea.md](BranchPruneIdea.md) ([español](BranchPruneIdea.es.md)).

All paths are relative to `backend/`:

| Package | Files |
| --- | --- |
| `lib/solvers/hamiltonian/branchPruner` (`bp`) | `dispatcher.go`, `v1.go` (take and give), `extend.go` (extend and close the line), `v1_test.go` |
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
└─ prune
   ├─ loop, at most n passes:
   │  ├─ walkBranches ─ takeAt (each vertex of each chain)  TAKE
   │  │                 ├─ takeBetween ─ splice, give
   │  │                 ├─ takeUnder ─ hangUnder ─ splice, give
   │  │                 └─ rotateUnder ─ PosaRotation, takeUnder     ROTATE (a stuck leaf)
   │  ├─ give(Detached) ─ giveBetween (firstNextTo, splice)          GIVE
   │  │                   └─ giveUnder
   │  └─ stop when nothing moved or isCycle
   └─ extendLine
      ├─ cutForks, give
      └─ until isCycle:
         ├─ searchLine(touches) ─ nextLines ─ PosaRotation / hangUnder / splitAt    ROTATE (the line's ends)
         ├─ hangUnderRoot or hangUnder, give
         └─ once all n vertices are on the line: searchLine(closes), then stop
```

## 1. Entry: `dispatcher.go`, `V1`

| Function | Credit | What it does | Why it's there |
| --- | --- | --- | --- |
| `GetSolver(version)` | user | Returns the `SolverFunc` for `version`; `""` gives `DEFAULT_VERSION` (`v1`). | The dispatcher pattern every solver follows, so the bench and future routes can choose a version by name. |
| `versions["v1"]` | user | Unpacks `(g graph.Graph, root uint32, errorOnDisjointed bool)` and calls `V1`. | `SolverFunc` takes `...any`; this keeps `V1` typed. |
| `V1(ctx, g, root, errorOnDisjointed)` | user | Builds the tree, runs `prune` and returns `isCycle`. | The typed entry point. `false` means "not found", not "none exists". |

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
| `extendLine(ctx, b, root)` | user | `cutForks`, `give`, then repeats: if every vertex is on the line, search for closing ends and stop; otherwise search for an end that touches a piece, hang the piece there (`hangUnderRoot` if that end is the root, `hangUnder` otherwise) and `give` the rest. | Each round adds at least one vertex, so at most `n` rounds. |
| `cutForks(b, root)` | user | The root keeps its first two sons; every other vertex with more than one son loses all of them. Pieces get the same treatment. | Rotations only work on a line. After this the tree is a line through the root and every piece is a plain chain. Raised the hit rate from 96% to 99.7% (n = 5–20). |
| `lineEnds(b, root)` | claude | The two ends of the line and its vertex count, or `ok = false` if the tree is not a line. With one son, the root is an end. | Used by `isCycle` and by every search step. |
| `searchLine(ctx, b, root, goal)` | claude | A breadth-first search over the lines one move apart (`nextLines`), on copies of the tree, until `goal(ends)` holds. Keeps that line. Each pair of ends is visited once, so it tries at most n² lines. Before searching, each half of the line gets its own branch label so rotations can run along a whole half. Checks `ctx` on every line. | One rotation is rarely enough. The search tries every pair of ends reachable by rotations. |
| `nextLines(b, root)` | claude | From each end `e` and each neighbour `a` of `e`: `splitAt` if `e` is the root, otherwise `PosaRotation(e, a)` and `hangUnder(e, a)`, each on a copy. | The moves of the search: a rotation inside one half, a rotation across the root (`hangUnder` takes the other half's stretch from `a` on), and a split at the root. |
| `splitAt(b, root, x)` | user | The root has one son and is adjacent to `x` further down the line: `x` and what hangs below it become the root's second son. | A Pósa rotation at the root end. Without it the root can never stop being an end. |
| `hangUnderRoot(b, root, x)` | claude | Makes `x` the root's second son and gives each son a fresh branch label. If `x` was inside a piece, the part above it stays a piece. | Used by `splitAt`, and by the extension when the root end touches a piece. A root with two edges stays an end forever without it; adding it removed about a third of the failures with a random root. |
| `closes(b, e1, e2)` | claude | The ends are adjacent. | The `goal` of the closing search. |
| `pieceNextTo(b, e1, e2)` | claude | An end and a detached vertex next to it. | The `goal` of the extension search, and how `extendLine` finds where to hang the piece. |

## 5. Tree helpers (`lib/structures/bfs`)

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

The copies in `searchLine` dominate the time on large graphs. Undoing moves instead of copying would remove them.

## Tests and data

- `v1_test.go`:
  - `TestV1CyclesAreValid`: 3000 graphs, n = 5–20, all three structures, half Hamiltonian and half random, random root. Every reported cycle is checked edge by edge against the graph.
  - `TestV1Cancelled`: an already cancelled `ctx` returns `context.Canceled`.
- `lib/structures/bfs/*_test.go`: branch labels, chains, cross edges, `FamilyOf`, edits and rotations.
- **Example dataset:** `docs/benchmark/branchPrune.jsonl` holds the hand-picked graphs used in the idea docs, in the bench's JSONL format and relabeled so the interesting root is vertex 0 (the bench always starts at vertex 0). Run it with:

  ```bash
  cd backend
  make run cmd ARGS="-graphs 0 -graph-output ../docs/benchmark/branchPrune.jsonl -csv-output ../docs/benchmark/branchPrune.csv -solvers held,brute,branch"
  ```

  `graph_type` in the CSV is the example's name. Expected answers: `branch` is `true` on all of them except `tugOfWar` (Hamiltonian, missed), `twoTriangles` and `petersen` (no cycle).

## Implementation issues

Found while tracing the examples:

- **The walk can tug a stretch back and forth.** In `tugOfWar`, leaf 5 takes the stretch `1 … 11` from the branch of leaf 10, and then 10 takes it back, in every pass. `prune` reports a move each time and uses all `n` passes for nothing. The cap ends the loop, but which branch ends up with the stretch decides what the line looks like, and here that line never closes. The walk has no memory of what it already moved.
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

Bugs found along the way:

- **`IsAncestorBranch` looped forever.** A fork that loses a son can keep an only son that still heads its own branch, and `PosaRotation` then reversed a stretch with two labels. `PosaRotation` now refuses a stretch whose vertices don't share one label.
- **The walk never ended once the tree was a cycle.** `rotateUnder` kept rotating a finished cycle and counted each rotation as a move. It now does nothing once the tree is a cycle.

The full log is in git history: `git show 6e08ce0:docs/BranchPrunerV1.md`.
