# Branch Shift: names to research

Every algorithm, rule and term that [BranchShift.md](BranchShift.md) uses or plans to use, with what it means for us and what to search for. Each section is ordered from what's already in the code to what's only planned.

**Status**:
- **in code**: branchShift or `DfsTree` already uses it.
- **planned**: in the "Next" list of BranchShift.md.
- **discussed**: came up while designing; not planned yet.
- **background**: needed to understand the rest.

A source is the original paper or the standard reference for the idea. Anything not marked otherwise is a well-known result you'll find in any graph theory or algorithms textbook (e.g. Diestel's *Graph Theory*, or Cormen et al.'s *Introduction to Algorithms*).

## The problem

| Name | What it is | For us | Status | Search for / source |
| --- | --- | --- | --- | --- |
| Hamiltonian cycle / Hamiltonian path | A cycle (path) through every vertex exactly once | The cycle is the goal; the path is "the line" | background | Any graph theory textbook |
| NP-completeness of Hamiltonian cycle and path | No known polynomial algorithm decides them | Why no algorithm can guarantee one complete line cheaply | background | Karp, *Reducibility Among Combinatorial Problems* (1972); Garey & Johnson, *Computers and Intractability* (1979) |
| co-NP, certificates of non-Hamiltonicity | A short proof that a graph has *no* cycle isn't expected to exist in general | Why proving "no" needs exhaustive search on graphs like Petersen | background | "NP vs co-NP", "Hamiltonian cycle co-NP" |
| Petersen graph | 10 vertices, 3-regular, 3-connected, no Hamiltonian cycle (hypohamiltonian) | The standard graph that no cheap rule proves | background | "Petersen graph", "hypohamiltonian graph" |
| Path cover, minimum leaf spanning tree | Fewest paths covering every vertex; spanning tree with fewest leaves | Weaker "line" goals that are still NP-hard | discussed | "minimum path cover NP-hard", "minimum leaf spanning tree" |

## Depth-first search and what it gives

| Name | What it is | For us | Status | Search for / source |
| --- | --- | --- | --- | --- |
| DFS tree, tree edges and back edges | In an undirected DFS every non-tree edge joins a vertex to an ancestor | Why sibling branches never touch in the fresh tree (no tug of war), and why a leaf always has a rotation | in code | Tarjan, *Depth-First Search and Linear Graph Algorithms* (SIAM J. Comput., 1972) |
| Preorder numbering (discovery order) | Number vertices in the order the DFS reaches them | `Num`/`Order`; subtrees become contiguous ranges | in code | "DFS preorder", "discovery time" |
| Low-link / lowpoint (`low1`) | Smallest preorder number a subtree reaches through one back edge | `Low1`; finds cut vertices | in code | Tarjan (1972); Hopcroft & Tarjan, *Efficient Algorithms for Graph Manipulation* (CACM, 1973) |
| Articulation point (cut vertex), bridge, biconnected components | A vertex/edge whose removal disconnects the graph | A cut vertex proves there's no cycle (`CutVertex`) | in code | "articulation points Tarjan", "biconnected components" |
| Second lowpoint (`low2`) | Second smallest number the subtree reaches | `Low2`; finds 2-vertex cuts that cut off a subtree | in code | Hopcroft & Tarjan, *Dividing a Graph into Triconnected Components* (SIAM J. Comput., 1973) |
| Separation pair (2-vertex cut), type-1 and type-2 pairs | Two vertices whose removal disconnects the graph; type 1 cuts off a subtree, type 2 a stretch of a tree path | The son scan finds type 1 (`CutPair`, V3); the line scan for type 2 along the line is still planned | in code | Same paper; "separation pairs type 1 type 2" |
| Triconnected components, SPQR tree | The graph split along all its 2-vertex cuts; the tree of those splits | What recursive splitting by 2-vertex cuts builds | discussed | Di Battista & Tamassia, *On-Line Maintenance of Triconnected Components with SPQR-Trees* (Algorithmica, 1996); Gutwenger & Mutzel, *A Linear Time Implementation of SPQR-Trees* (2001), which corrects errors in the 1973 paper |

## Moves on the line

| Name | What it is | For us | Status | Search for / source |
| --- | --- | --- | --- | --- |
| Pósa rotation, rotation–extension | Path `… b → x … c` with `c ~ b` becomes `… b → c … x`: same vertices, new end | `RotateTail` | in code | Pósa, *Hamiltonian Circuits in Random Graphs* (Discrete Math., 1976) |
| Pósa's lemma | The ends reachable by rotations have all their neighbours next to those ends on the path | Where the candidate cut for the toughness check comes from | discussed | "Pósa lemma", "rotation extension technique" |
| Or-opt (segment insertion) | Move a segment of a tour to another place, possibly reversed | What `TryMove` does: insert the stretch `targetBeg … targetEnd` between `beg` and `end` | in code | Or, PhD thesis, Northwestern University (1976); "Or-opt move" |
| 2-opt | Remove two edges and reconnect by reversing the stretch between them | The old branch's `flip`, and the planned insertion move for a lone vertex | discussed | Croes, *A Method for Solving Traveling-Salesman Problems* (Operations Research, 1958) |
| Lin–Kernighan, LKH | Chains of k-opt moves; LKH is the standard strong TSP heuristic | What the community uses on FHCP-style instances | background | Lin & Kernighan (Operations Research, 1973); Helsgaun, *An Effective Implementation of the Lin–Kernighan Traveling Salesman Heuristic* (EJOR, 2000) |

## Rules that prove or prune

| Name | What it is | For us | Status | Search for / source |
| --- | --- | --- | --- | --- |
| Degree ≤ 1 | Such a vertex can't be on a cycle | The early stop every solver shares | in code | — |
| Forced edges (degree-2 rule) | A degree-2 vertex's two edges are in every Hamiltonian cycle | `IsForceEdge`: moves never remove them | in code | Vandegriend & Culberson, *The Gn,m Phase Transition is Not Hard for the Hamiltonian Cycle Problem* (JAIR, 1998) |
| Backtracking pruning rules | Dead ends, forced-edge cascades, connectivity of what's left | Making the exact fallback fast | discussed | Same paper; Martello, *An Enumerative Algorithm for Finding Hamiltonian Circuits in a Directed Graph* (ACM TOMS, 1983) |
| 2-connectivity | Every Hamiltonian graph is 2-connected | Cut vertex ⇒ no cycle | in code | Any graph theory textbook |
| Toughness, 1-tough | Removing any `S` leaves at most `\|S\|` components; every Hamiltonian graph is 1-tough | A 2-vertex cut with 3 or more sides proves "no" (V3's `tough`); larger `S` from the rotation search is still discussed | in code | Chvátal, *Tough Graphs and Hamiltonian Circuits* (Discrete Math., 1973) |
| Dirac, Ore, Bondy–Chvátal closure | Degree conditions that *guarantee* a cycle | Background in HamiltonianCycle.md | background | Dirac (1952); Ore (1960); Bondy & Chvátal (1976) |

## Splitting the problem

| Name | What it is | For us | Status | Search for / source |
| --- | --- | --- | --- | --- |
| Decomposition along 2-vertex cuts, with a dummy vertex | A cycle crosses a cut `{u, v}` once each way, so each side needs a `u → v` path; a degree-2 dummy `w` turns that into a cycle problem | The cuts on the fresh tree (V3's `piece`); the line division is still planned | in code | "Hamiltonian cycle 2-vertex cut decomposition", "separation pair reduction" |
| Divide and conquer | Split, solve each part, merge | The merge-sort analogy for the splits | background | Any algorithms textbook |
| Tree decomposition, treewidth DP | Dynamic programming over small separators; exponential only in their size | The general form of splitting by cuts larger than 2 | discussed | Bodlaender, *A Tourist Guide through Treewidth* (1993); Cygan et al., *Solving Connectivity Problems Parameterized by Treewidth in Single Exponential Time* ("Cut & Count", FOCS 2011) |

## Search strategies

| Name | What it is | For us | Status | Search for / source |
| --- | --- | --- | --- | --- |
| Potential function (monotone measure) | A quantity that improves with every step and can only improve a bounded number of times, so the process stops | Line length plus seen tails: why the walk always ends | in code | "potential function termination", "amortized analysis potential method" |
| Large neighbourhood search (LNS) | Destroy part of a solution and rebuild it exactly or heuristically | The exact window repair and closing window (V2) | in code | Shaw, *Using Constraint Programming and Local Search Methods to Solve Vehicle Routing Problems* (CP, 1998) |
| Tabu search | Forbid recently undone moves for a while | Option 2 against the tug of war, not taken | discussed | Glover, *Tabu Search, Part I* (ORSA J. on Computing, 1989) |
| Limited discrepancy search (LDS) | Search solutions in order of how many choices differ from a heuristic | Searching for cycles close to the line first | discussed | Harvey & Ginsberg, *Limited Discrepancy Search* (IJCAI, 1995) |
| Order maintenance (gap labels) | Keep "who comes first" in a list under inserts without renumbering everything | Option 2 for depth without a cascade, not taken | discussed | Dietz & Sleator, *Two Algorithms for Maintaining Order in a List* (STOC, 1987) |

## Exact solvers and benchmarks

| Name | What it is | For us | Status | Search for / source |
| --- | --- | --- | --- | --- |
| Backtracking (brute force) | Extend a path one vertex at a time and undo on dead ends | `bruteForce`, the ground truth in tests; `hamiltonianPath`, the windows' own path search | in code | Any algorithms textbook |
| Held–Karp / Bellman dynamic programming | O(n²·2ⁿ) DP over subsets | `heldKarp`; usable on pieces up to about 28 vertices | in code | Bellman (JACM, 1962); Held & Karp (J. SIAM, 1962) |
| Reduction of Hamiltonian cycle to TSP | Weight 1 for edges, 2 for non-edges: a tour of cost n is a Hamiltonian cycle | How TSP solvers are used on FHCP | background | Any TSP text |
| Concorde (branch-and-cut) | Exact TSP solver | The exact reference on large instances | background | Applegate, Bixby, Chvátal & Cook, *The Traveling Salesman Problem: A Computational Study* (2006) |
| FHCP Challenge Set | 1001 structurally hard Hamiltonian cycle instances (66–9528 vertices) | The community graphs in `benchmark/data/fhcp` | background | Haythorpe, *FHCP Challenge Set: The First Set of Structurally Difficult Instances of the Hamiltonian Cycle Problem* (2018) |
| TSPLIB `.hcp` format, graph6 `.g6` format | File formats of the community datasets | The `decoders` package | in code | Reinelt, *TSPLIB* (1991); McKay, graph6 format (nauty); House of Graphs |

## Where to start

1. **Tarjan (1972) and Hopcroft & Tarjan (1973):** everything about the DFS tree, `low1`/`low2` and the cuts comes from these two.
2. **Pósa (1976), and Or-opt and 2-opt:** the moves on the line.
3. **Chvátal (1973):** toughness, the planned "no" proof.
4. **Vandegriend & Culberson (1998):** forced edges and pruning rules, for the exact fallback.
5. **Shaw (1998), on LNS:** the window repair idea.
6. **Haythorpe (2018):** what makes the FHCP graphs hard.
