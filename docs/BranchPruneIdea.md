# Branch & Prune: the idea

The core concept of the branch & prune Hamiltonian cycle solver, what v1 does with it, and where it falls short. [Español](BranchPruneIdea.es.md). Function by function: [BranchPruneImplementation.md](BranchPruneImplementation.md). Background (Dirac, Chvátal, Pósa rotations): [HamiltonianCycle.md](HamiltonianCycle.md).

## In one paragraph

Build a BFS tree from a root. A Hamiltonian cycle cut at the root is a single line, and in the tree it shows up as two branches going down from the root that meet at the bottom. So the solver tries to turn the tree into that line by repeating three steps:

1. **Take** stretches of other branches into a branch.
2. **Give** the vertices a take left behind to other branches.
3. **Rotate** (Pósa) when there are no other options.

It stops when the tree is a single line through every vertex with adjacent ends: that is the cycle.

## The cycle as a line

Cut one of the root's two edges in the cycle and the cycle becomes a line that starts at the root and ends at one of its neighbours, which sits on **level 1** of the BFS. In the tree, the line goes down one branch and back up the other.

```
        0                       0 ─ 1 ─ 2 ─ 3 ─ 4 ─ 5
       / \                      └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘
      1   5          →
      |   |                     down: 0 → 1 → 2 → 3
      2   4                     up:   3 → 4 → 5, and 5 is adjacent to 0
       \ /
        3
```

What the tree keeps:

- **Tree edges**: each vertex hangs from one parent, the first the BFS found.
- **Cross edges**: every other edge of the graph (`┄` in the drawings). These are what the moves use to reconnect things.
- **Branches**: a new branch starts at every fork, so a branch is a stretch with no forks in it. Moves cut and join branches.

## The three steps

### 1. Take

A vertex `v` of branch A looks at its neighbours in other branches. If a stretch of branch B fits next to `v`, A takes it.

**Between `v` and its parent `p`** (or its son): `p` touches `f` in B, `v` touches `a` in B, and `f … a` is a stretch of B.

```
before                                 after

A:   p ─────────────── v               A:   p ─ f ─ … ─ a ─ v
     ┊                 ┊       →
B:   … ─ f ─ … ─ a ─ rest              B:   …               rest  ← now a detached piece
```

**Under a leaf `v`**: `v` touches `a` in B. Hang under `v` the stretch `a` drags along: down to the end of its chain if `a` has sons, or up to the top of its branch if `a` is a leaf.

```
A:   … ─ v                             A:   … ─ v ─ a ─ … ─ tail
         ┊                     →
B:   … ─ a ─ … ─ tail                  B:   …
```

These are the design's cases 1–3 ([below](#the-original-design-and-what-v1-kept)): insert a stretch of B next to `v`, on one side or the other.

### 2. Give

What hung below a taken stretch is left without a place: a **detached piece**. Pieces go back into the tree the same way: between two adjacent tree vertices they both touch, or under a leaf.

```
piece:  t ─ … ─ e                      p ─ e ─ … ─ t ─ x
        ┊       ┊              →
tree:   x ───── p   (p parent of x)
```

A piece that fits nowhere stays detached for now.

### 3. Rotate

When no take or give works, change the line's end without changing its vertices. A Pósa rotation: if the end `c` is adjacent to an earlier vertex `b`, reverse the stretch after `b`.

```
a → b → x → y → c      (c adjacent to b)     →     a → b → c → y → x      new end: x
```

The new end has other neighbours, and maybe one of them is a piece, or the other end.

v1 rotates in two places:

- **During the walk:** a stuck leaf tries one rotation and keeps it only if a take follows.
- **At the end:** a search over every pair of line ends reachable by rotations. It hangs a piece at any end that touches one, and once every vertex is on the line, it rotates until the ends are adjacent.

## The whole run

```
BFS tree
   │
   ├─► take ─► give ─┐   repeat while something moves (at most n passes)
   │◄────────────────┘
   │
cut every fork            the tree becomes a line through the root, plus loose pieces
   │
   ├─► rotate until an end touches a piece, hang it there, give ─┐   at most n rounds
   │◄────────────────────────────────────────────────────────────┘
   │
rotate until the ends are adjacent ─► cycle, or "not found"
```

## Examples

Every example is in `docs/benchmark/branchPrune.jsonl` (`graph_type` is the name), relabeled so the root is vertex 0. The trees below are the real states v1 goes through.

```bash
cd backend
make run cmd ARGS="-graphs 0 -graph-output ../docs/benchmark/branchPrune.jsonl -csv-output ../docs/benchmark/branchPrune.csv -solvers held,brute,branch"
```

### `seven`: take is enough

```mermaid
graph LR
  0 --- 1 --- 2 --- 3 --- 4 --- 5 --- 6
  0 --- 5
  0 --- 6
```

```
BFS                          take under 3 (4 is a leaf: up to          take under 5
                             the top of its branch, 5)
0                            0                                         0
├─ 1 ─ 2 ─ 3   3 ┄ 4         ├─ 1 ─ 2 ─ 3 ─ 4 ─ 5   5 ┄ 6              └─ 1 ─ 2 ─ 3 ─ 4 ─ 5 ─ 6
├─ 5 ─ 4       5 ┄ 6         └─ 6                                      6 ┄ 0: cycle
└─ 6
```

### `ravc`: a branch that must give pieces away

```
          r
       /  |  \
      a   v   c          x ┄ u   (same level)
      |  / \  |          w ┄ y   (same level)
      x u   w y
```

`v`'s subtree can't be a line that starts at `v`, yet the graph is Hamiltonian. The walk down `a`:

1. Leaf `x` touches `u` (a leaf): `r → a → x → u`. `v` is left with one son, `w`.
2. Leaf `u` touches `v`, which has a son: it takes `v` down to its tail, giving `r → a → x → u → v → w`.
3. Leaf `w` touches `y` (a leaf): it takes `y` up to its branch's top `c`, giving `r → a → x → u → v → w → y → c`, and `c ┄ r` closes the cycle.

### `ladder2x3`: no level rules needed

```
t1 ─ t2 ─ t3          root t2
|    |    |           BFS: t2 → t1 → b1,  t2 → t3 → b3,  t2 → b2
b1 ─ b2 ─ b3
```

`b1` takes `b2`, then `b2` takes `b3` up to `t3`: `t2 → t1 → b1 → b2 → b3 → t3 ┄ t2`. The design worried that this needs looking one level down; v1 takes along any cross edge, so levels don't matter.

### `extension`: cut the forks, hang the pieces

```mermaid
graph LR
  0 --- 1
  0 --- 2
  0 --- 5
  1 --- 3
  1 --- 4
  2 --- 4
  3 --- 5
```

```
after take/give         cut forks, give           root end touches 5:          rotate end 2 on the root
                                                  5 hangs under the root,
                                                  piece 3 goes under 5
0                       0                         0                            0
└─ 1                    └─ 1 ─ 4 ─ 2              ├─ 1 ─ 4 ─ 2                 ├─ 5 ─ 3
   ├─ 3 ─ 5                                       └─ 5 ─ 3                     └─ 2 ─ 4 ─ 1
   └─ 4 ─ 2             piece: 3 ─ 5
                                                  line 2-4-1-0-5-3,            ends 3 and 1 are
                                                  ends don't meet              adjacent: cycle
```

### `closingSearch`: everything on the line, ends apart

```
take/give gives the line    0 ─ 1 ─ 2 ─ 3 ─ 4 ─ 5         ends 0 and 5 are not adjacent

split at the root on 4      0 ─ 1 ─ 2 ─ 3                 ends 3 and 5
                            0 ─ 4 ─ 5

rotate end 3 on the root    0 ─ 3 ─ 2 ─ 1                 ends 1 and 5 are adjacent:
                            0 ─ 4 ─ 5                     cycle 0-4-5-1-2-3-0
```

### Tug of war

`tugOfWar` (12 vertices, every vertex with 2 or 3 edges) is Hamiltonian, and v1 misses it from root 0.

```
BFS from 0
0
├─ 3 ─ 5 ─ 1             1 ┄ 9, 1 ┄ 10
├─ 4
│  ├─ 2 ─ 10
│  └─ 7 ─ 11             7 ┄ 8, 11 ┄ 9
└─ 8 ─ 6 ─ 9
```

After the first pass, the walk has built one long branch:

```
0
├─ 3 ─ 5
└─ 4 ─ 2 ─ 10 ─ 1 ─ 9 ─ 6 ─ 8 ─ 7 ─ 11
```

From then on, every pass does the same two moves: leaf 5 takes the stretch `1 … 11`, and then leaf 10 takes it back. Each pass reports a move, so the loop runs all 12 passes and ends where it started. The final line is `5-3-0-4-2-10-1-9-6-8-7-11`, its ends 5 and 11 are not adjacent, and no chain of rotations makes them adjacent. A real cycle is `0-3-5-1-10-2-4-7-11-9-6-8-0`: the line uses the edges `1-9` and `8-7`, where the cycle needs `5-1`, `4-7`, `11-9` and `8-0`. From any root other than 0 and 8, v1 finds it.

### No cycle: `twoTriangles`, `petersen`, `k4`

- `twoTriangles` (two triangles joined by one edge) and `petersen` have no Hamiltonian cycle. v1 answers `false`, but only because it ran out of moves; it has no way to prove it.
- `k4` is found right away.

## The original design and what v1 kept

The first design walked branch A level by level and, at each vertex `cur`, looked for cross edges into branch B on the same level or the one above. It saved `({before, cur, after}, level)` and climbed B from the target `x`:

| Case | Climbing B finds… | Result | In v1 |
| --- | --- | --- | --- |
| 1 | The root, and `cur` is the end of the line | Append the stretch of B at the end | `takeUnder` / `hangUnder` (no level rule) |
| 2 | A vertex `y` adjacent to `after` | Insert `x … y` between `cur` and `after` | `takeBetween` with `v`'s son |
| 3 | A vertex `y` adjacent to `before` | Insert `y … x` between `before` and `cur` | `takeBetween` with `v`'s parent |
| 4 | Nothing | Leave a **pin** at that level and come back later | Not implemented |

| Design rule | In v1 |
| --- | --- |
| Rescan inserted levels after each insertion | After inserting above `v`, the walk goes back to the parent and passes over the stretch |
| Orphan vertices: the end of the line goes down a tree edge | Orphans become detached pieces and are **given** (`give`) |
| Look one level down / both directions | Not needed: takes use any cross edge, regardless of level |
| Every parent of a vertex is kept | One parent per vertex; the rest are cross edges |
| Inner replacements (Pósa rotations) | `rotateUnder` during the walk, and the rotation search at the end |
| Several branches fit the same gap: choice points with backtracking | Not implemented: v1 is greedy and takes the first move that fits |
| Termination: pieces only flow into the line, one rotation per new end | A cap of `n` passes, `n` extension rounds, and each pair of ends tried once |
| Pruning: a subtree with fewer than 2 edges to the rest, a level with one vertex | Not implemented |
| Root = lowest-degree vertex | The caller picks the root; the bench uses 0. Measured: the **highest**-degree root works better |

## Shortcomings and issues

Seen in v1:

1. **It can't say "no".** `false` means "not found". Without the design's pruning and backtracking, there is no proof that a graph has no cycle (`petersen`, `twoTriangles`).
2. **Greedy, with no memory.** Every step takes the first move that fits and never comes back to the others. Branches can pass a stretch back and forth (the [tug of war](#tug-of-war)), and the pass cap is the only thing that stops them. This is the design's open question "give or take: which branch keeps the line" showing up in practice.
3. **The line can lock in the wrong edges.** A rotation swaps one edge. When the line uses two or more edges the cycle doesn't (as in `tugOfWar`), no chain of single rotations closes it.
4. **It depends on the root.** Every failure seen so far was solved from other roots. Low-degree roots fail most: by root degree, 16% of runs failed with degree 2, 8% with 3, 6% with 4, 3% with 5 and none with 6 or more (n = 5–84, random root). Retrying from the highest-degree roots found every cycle in 3600 test graphs within 7 roots, but v1 tries one root.
5. **It depends on the first parent and on neighbour order.** The tree keeps one parent per vertex, and on list graphs Go map order changes which one. The same graph and root can fail or succeed between runs.
6. **Hard spot: sparse graphs.** Graphs with 1.2–1.4 edges per vertex fail most, and the missing vertices are usually chains of degree-2 vertices that touch the line only at their two ends.
7. **Fixed cost.** On small graphs brute force wins: the BFS, the walk and the copies the rotation search makes cost tens of microseconds, while brute force's first path usually works in about a microsecond.

## Results

Bench run (`-vert-range 8-24 -density 0.1-0.35 -graphs 3000`, root 0, analyzed with duckdb):

| Generator | Hamiltonian graphs | v1 found | Cycles claimed that don't exist | v1 median | Brute force median | Held–Karp median |
| --- | --- | --- | --- | --- | --- | --- |
| `hamiltonian` | 1502 | 1501 (99.93%) | 0 | 27 µs | 1.3 µs | 950 µs |
| `random` | 1211 | 1209 (99.83%) | 0 | 37 µs | 2.2 µs | 1.2 ms |

Which step finished the job (one-off instrumented run, Hamiltonian graphs with n = 5–30, random root):

| Finished by | Share |
| --- | --- |
| Take and give alone | 62% |
| Closing search (everything already on the line) | 15% |
| Extension, then closing | 23% |
| Not found | 0.4% |

## Next

- Remember moves inside a pass so a stretch can't go back where it came from, or decide which branch keeps it.
- Choice points and backtracking over takes, as designed, to turn "not found" into a real answer.
- The design's pruning rules, to prove "no" cheaply.
- A move stronger than one rotation (swap two edges, or undo an earlier placement).
- Root choice: highest degree first, then retries.
