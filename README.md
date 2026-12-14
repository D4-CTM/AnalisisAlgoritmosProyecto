# Analisis de Algoritmos proyecto Grupo \#1

> [!IMPORTANT]
> As a prerequisite Golang must be installed in the system.

## How to run
The backend has two programs, each with its own `main.go`:

| App | Source | What it is |
| --- | --- | --- |
| `web` | `backend/src/web` | The HTTP API (see [Endpoints](#endpoints)). |
| `cmd` | `backend/src/cmd` | The benchmark CLI (see [Benchmark CLI](#benchmark-cli)). |

Run everything from `backend/` with `make`:
```bash
cd backend
go mod tidy
# This will take some seconds the first time as it will fetch the gin dependency.

make run web                 # start the API
make run cmd ARGS="-h"       # run the benchmark CLI; its flags go in ARGS

make build web               # -> bin/web
make build cmd               # -> bin/cmd
```

Without `make`, use `go run ./src/web` or `go run ./src/cmd <flags>` from `backend/`.

By default the API runs on `http://localhost:5461`. Stop it with `ctrl + c`.

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/api/graph/clique` | Generate a graph guaranteed to contain a `k`-clique. |
| `POST` | `/api/graph/:creationStrategy` | Generate a graph: `random`, `hamiltonian` or `nonHamiltonian`. |
| `PUT` | `/api/graph/decode/:format` | Decode a downloaded graph: `hcp` or `graph6`. |
| `PUT` | `/api/graph/:graphType/hamiltonian[/:version]` | Check whether a graph has a Hamiltonian cycle and how long it took. |
| `PUT` | `/api/graph/:graphType/hamiltonian/cycle[/:solver]` | Search a graph for a Hamiltonian cycle and return the cycle found. |
| `PUT` | `/api/graph/:graphType/clique[/:solver]` | Check whether a graph has a `k`-clique (`?k=5` default) and return the vertices found. |
| `GET` | `/api/clique/casino` | Run the Casino VIP Collusion Detector scenario (`?solver=coreSwap\|bk\|bk2`). |
| `POST` | `/api/pairBetting/profitable` | Generate a pair betting instance guaranteed to hold a subset with a risk-free profit of at least `target`. |
| `POST` | `/api/pairBetting/:creationStrategy` | Generate a pair betting instance: `random`. |
| `PUT` | `/api/pairBetting/solve/:solver[/:version]` | Check whether the auctioneer can accept orders with a risk-free profit of at least `?target=` (`1` default) and return the accepted orders. |
| `PUT` | `/api/graph/:graphType/drawer/:format` | Draw a graph: `mermaid` or `dot`. |
| `PUT` | `/api/graph/:graphType/bfs/drawer/:format` | Draw the graph's BFS tree: `mermaid` or `dot`. |
| `GET` | `/api/alg/3` | Placeholder. |

Invalid input returns `400` with `{"error": "..."}`.

### Graph types
| `kind` | `?type=` | Structure | Weights | Use |
| --- | --- | --- | --- | --- |
| `0` | `matrix` | Adjacency matrix | Yes | Casual / showcase mode. |
| `1` | `list` | Adjacency list | Yes | Casual / showcase mode. |
| `2` | `bitmap` | Bitmap | **No** | Real tests: the smallest and fastest structure for the Hamiltonian solver. |

The bitmap only stores which vertices are connected, so it takes about `verts² / 8` bytes (10k vertices ≈ 12.5 MB, against 400 MB for a matrix).
It is never picked by `dfm`: it can only be created with `?type=bitmap`.

### `POST /api/graph/:creationStrategy`
Generates a graph with the given strategy. An unknown strategy returns `400`.
- `random`: see [`random`](#random) below.
- `hamiltonian`: see [`hamiltonian`](#hamiltonian) below.
- `nonHamiltonian`: see [`nonHamiltonian`](#nonhamiltonian) below.

#### `random`
Generates a random undirected **connected** graph where **every vertex has at least 2 edges**.
There is no guarantee the graph is Hamiltonian (nor that it isn't). It starts with a random cycle, then hangs paths of new vertices between two vertices already placed, so every vertex enters with 2 edges; the remaining edges are added at random. Vertex labels are shuffled.
With `edges == verts` the result is always a single cycle.

Request body:
```json
{
  "verts": 5,
  "edges": 7,
  "dfm": 0.5
}
```
- `verts`: number of vertices (at least 3).
- `edges`: number of edges. Must be `>= verts` and `<= verts * (verts - 1) / 2`.
- `dfm` (Density For Matrix): if the graph's density (`2 * edges / (verts * (verts - 1))`) is greater than `dfm`, an adjacency matrix is used; otherwise an adjacency list. Must be `>= 0`. Ignored when `?type` is given.

Query parameters:
- `type` (optional): `matrix`, `list` or `bitmap`. Skips the `dfm` density calculation and builds that structure directly. This is the only way to create a bitmap.

Response:
```json
{
  "kind": 0,
  "data": [ ... ]
}
```
- `kind`: `0` = adjacency matrix, `1` = adjacency list, `2` = bitmap.
- `data`: the graph itself.
  - Matrix: a flat, row-major `[]float32`.
  - List: a `[]map[uint32]float32` (one map of `neighbor: weight` per vertex).
  - Bitmap: a flat, row-major `[]uint64`. Each vertex owns `ceil(verts / 64)` words, and bit `j` of vertex `i`'s row is set when `i` and `j` are connected.

> [!WARNING]
> Bitmap words go up to `2^64 - 1`, which JavaScript's `JSON.parse` can't represent exactly (it rounds anything above `2^53`).
> Handle bitmaps with tools that keep 64-bit integers, such as Go or Python.

Example:
```bash
curl -X POST http://localhost:5461/api/graph/random \
  -H "Content-Type: application/json" \
  -d '{"verts": 5, "edges": 7, "dfm": 0.5}'

# Force a bitmap, ignoring dfm
curl -X POST "http://localhost:5461/api/graph/random?type=bitmap" \
  -H "Content-Type: application/json" \
  -d '{"verts": 5, "edges": 7}'
```

#### `hamiltonian`
Same request and response as `random`, but the graph is guaranteed to have a Hamiltonian cycle: every vertex is first placed on the cycle `0 -> 1 -> ... -> n-1 -> 0`, then the remaining edges are added at random.

- `verts`: at least 3.
- `edges`: must be `>= verts` and `<= verts * (verts - 1) / 2`.

Example:
```bash
curl -X POST http://localhost:5461/api/graph/hamiltonian \
  -H "Content-Type: application/json" \
  -d '{"verts": 5, "edges": 7, "dfm": 0.5}'
```

#### `nonHamiltonian`
Same request and response as `random`, but the graph is guaranteed to have **no** Hamiltonian cycle. It is two blocks that share a single cut vertex: each block starts as a cycle through it, and the remaining edges are added at random inside the blocks. A Hamiltonian cycle would have to pass through the cut vertex twice, so none exists. The graph is still connected and every vertex has at least 2 edges, and vertex labels are shuffled.

- `verts`: at least 5.
- `edges`: must be `>= verts + 1` (the two cycles) and at most `3 + (verts - 2) * (verts - 3) / 2` (a complete triangle and a complete block with the rest).

Example:
```bash
curl -X POST "http://localhost:5461/api/graph/nonHamiltonian?type=list" \
  -H "Content-Type: application/json" \
  -d '{"verts": 8, "edges": 12}'
```

### `PUT /api/graph/decode/:format`
Decodes a graph written in a community format and returns it like the generators do, so it can be sent to every endpoint that takes a graph. An unknown `:format` returns `400`.

| `:format` | Body | Sources |
| --- | --- | --- |
| `hcp` | A TSPLIB HCP file with an `EDGE_LIST` section. Vertices are 1-based in the file and 0-based in the result. | TSPLIB `alb*.hcp`, the FHCP Challenge Set |
| `graph6` | One graph6 line, optionally prefixed by `>>graph6<<`. Files with several graphs must be sent one line at a time. | House of Graphs, nauty |

The body is the raw file (max 32 MiB). Every edge gets weight `1`.

Query parameters:
- `output` (optional): `matrix`, `list` or `bitmap` (default).

Response: the same `kind` and `data` as [`POST /api/graph/:creationStrategy`](#post-apigraphcreationstrategy).

Example:
```bash
curl -X PUT "http://localhost:5461/api/graph/decode/graph6?output=list" --data-binary 'C~'
# {"data":[{"1":1,"2":1,"3":1},{"0":1,"2":1,"3":1},{"0":1,"1":1,"3":1},{"0":1,"1":1,"2":1}],"kind":1}

curl -X PUT http://localhost:5461/api/graph/decode/hcp --data-binary @alb1000.hcp
```

### Endpoints that take a graph
The following endpoints all receive a graph produced by one of the generators or the decoder above:

- `:graphType`: `0` (matrix), `1` (list) or `2` (bitmap), i.e. the `kind` returned by the generator.
- Body: the `data` field returned by the generator (max 32 MiB). The graph must be undirected (symmetric), with weights `> 0` and no self loops; a matrix must be square, and a bitmap's length must match `verts * ceil(verts / 64)`.
- `?useBitmap=true` (optional): converts a matrix or list into a bitmap after parsing it, dropping the weights. Useful to run the solver on a graph you already have in another format.

### `PUT /api/graph/:graphType/hamiltonian[/:version]`
Checks whether the graph has a Hamiltonian cycle (a cycle visiting every vertex exactly once). The graph needs at least 3 vertices.
Weights are ignored, so the solver behaves the same on every graph type.

`:version` (optional) picks the solver. Anything else returns `400`.
- `v2` (default): converts the graph to a bitmap and backtracks over it directly. Fails up front if any vertex has 1 or fewer edges.
- `v1`: the original backtracking over the generic graph interface. Kept for comparison: it's roughly 13–25x slower.

Response:
```json
{
  "isHamiltonian": true,
  "version": "v2",
  "duration": {
    "nanoseconds": 7694,
    "microseconds": 7,
    "milliseconds": 0
  }
}
```
- `version`: the solver that ran.
- `duration`: time spent in the whole solver call, including the conversion to a bitmap (which costs nothing when the graph is already a bitmap). Parsing the request isn't counted.

If the client disconnects, the search stops and the request ends with `400`.

Example:
```bash
curl -X PUT http://localhost:5461/api/graph/1/hamiltonian \
  -H "Content-Type: application/json" \
  -d '[{"1": 1, "2": 1}, {"0": 1, "2": 1}, {"0": 1, "1": 1}]'

# Same triangle as a bitmap: vertex 0 -> bits 1,2 (6), vertex 1 -> bits 0,2 (5), vertex 2 -> bits 0,1 (3), solved with v1
curl -X PUT http://localhost:5461/api/graph/2/hamiltonian/v1 \
  -H "Content-Type: application/json" \
  -d '[6, 5, 3]'
```

### `PUT /api/graph/:graphType/hamiltonian/cycle[/:solver]`
Searches the graph for a Hamiltonian cycle and returns it. Unlike `/hamiltonian[/:version]`, most of these solvers may give up, so the answer has three values.
Weights are ignored.

`:solver` (optional) picks the solver, each in its default version. Anything else returns `400`.
- `branching` (default): the final solver, which composes reductions, the path cover and the exact windows.
- `pathCover`, `posa`, `windows`, `reductions`: the solvers it is built from, kept for comparison.
- `exactWindow`: the exact window search (backtracking up to 12 vertices, Held–Karp up to 20) run on the whole graph. It is exact: it answers `found` or `provenNone`, never `notFound`. Graphs with more than 20 vertices return `400`.

Response:
```json
{
  "isHamiltonian": true,
  "status": "found",
  "cycle": [0, 4, 2, 1, 3],
  "solver": "branching",
  "duration": {
    "nanoseconds": 41210,
    "microseconds": 41,
    "milliseconds": 0
  }
}
```
- `status`: `found` (a cycle is in `cycle`), `notFound` (the search gave up: a cycle may or may not exist) or `provenNone` (a reduction proved there is none).
- `cycle`: the vertices in cycle order, in the graph's own labels. The last vertex connects back to the first. Empty unless `status` is `found`.
- `duration`: same as in `/hamiltonian[/:version]`.

If the client disconnects, the search stops and the request ends with `400`.

Example:
```bash
curl -X PUT http://localhost:5461/api/graph/1/hamiltonian/cycle/posa \
  -H "Content-Type: application/json" \
  -d '[{"1": 1, "2": 1}, {"0": 1, "2": 1}, {"0": 1, "1": 1}]'
```

### `PUT /api/graph/:graphType/clique[/:solver]`
Checks whether the graph contains a clique of size `k` (`?k=5` by default, must be `>= 1`).
`:solver` (optional) picks the solver: `coreSwap` (default), `bk` (Bron–Kerbosch v1) or `bk2` (Bron–Kerbosch v2 with degeneracy ordering).

Response:
```json
{
  "hasClique": true,
  "k": 5,
  "clique": [0, 1, 2, 3, 4],
  "solver": "coreSwap",
  "duration": {
    "nanoseconds": 4200,
    "microseconds": 4,
    "milliseconds": 0
  }
}
```

### `GET /api/clique/casino`
Runs the **Casino VIP Collusion Detector** scenario (18 VIP players, target syndicate size `k = 5`, with a hidden 5-player collusion ring and 4-player decoys) using `?solver=coreSwap|bk|bk2` (default `coreSwap`), returning the full player list, edges, detected suspect syndicate and solver duration.

### `POST /api/pairBetting/:creationStrategy`
Generates a pair betting market: `candidates` racers (at least 2) and `orders` bets (at most 65536) "`first` finishes before `second`", each paying 1 per unit if it wins, bought at `price` (in `[0, 1]`) for `quantity` units. `random` draws every order at random, with no guarantee either way.
`POST /api/pairBetting/profitable` takes the same body plus `target` (in `(0, 10]`) and plants a cycle of bets that guarantees that profit.

```bash
curl -X POST http://localhost:5461/api/pairBetting/profitable \
  -H "Content-Type: application/json" \
  -d '{"candidates": 4, "orders": 8, "target": 1}'
# {"candidates":4,"orders":[{"first":2,"second":0,"price":0.62,"quantity":7}, ...]}
```

### `PUT /api/pairBetting/solve/:solver[/:version]`
The body is an instance as returned above. Checks whether the auctioneer can accept a subset of its orders whose revenue covers the payout in every finishing order and leaves a profit of at least `?target=` (`1` by default, must be positive).
`:solver` picks the solver: `bruteForce` (exact; at most 20 candidates and 63 orders, slow past ~10 candidates) or `cycleGreedy` (heuristic: disjoint cycles of 2 and 3 bets; `false` means none were found, not that no subset exists). `:version` defaults to `v1`.

`accepted` holds the indices of the accepted orders, ascending, and is empty when `profitable` is `false`.

```json
{
  "profitable": true,
  "target": 1,
  "accepted": [0, 3, 5],
  "solver": "bruteForce",
  "version": "v1",
  "duration": {
    "nanoseconds": 52000,
    "microseconds": 52,
    "milliseconds": 0
  }
}
```

### `PUT /api/graph/:graphType/drawer/:format`
Draws the graph. `:format` picks the output; anything else returns `400`.

| `:format` | Output | Download name | `Content-Type` |
| --- | --- | --- | --- |
| `mermaid` | [Mermaid](https://mermaid.js.org/) flowchart | `graph.mmd` | `text/plain` |
| `dot` | [Graphviz](https://graphviz.org/) undirected graph | `graph.dot` | `text/vnd.graphviz` |

The response body is the drawing itself (not JSON), sent as a download. Edge weights are shown as labels; bitmap edges have none.

Example:
```bash
curl -X PUT http://localhost:5461/api/graph/1/drawer/mermaid \
  -H "Content-Type: application/json" \
  -d '[{"1": 3.5}, {"0": 3.5}]'

curl -X PUT http://localhost:5461/api/graph/1/drawer/dot \
  -H "Content-Type: application/json" \
  -d '[{"1": 3.5}, {"0": 3.5}]' \
  -o graph.dot
dot -Tpng -o graph.png graph.dot
```

### `PUT /api/graph/:graphType/bfs/drawer/:format`
Draws the BFS tree of the graph, starting at `?root=` (default `0`), in the same formats (downloaded as `bfs.mmd` / `bfs.dot`).
Tree edges are arrows from parent to son; the graph's other edges are dotted (Mermaid) or dashed gray (DOT). Vertices that can't be reached from the root are left out.

Example:
```bash
curl -X PUT "http://localhost:5461/api/graph/2/bfs/drawer/dot?root=0" \
  -H "Content-Type: application/json" \
  -d '[6, 5, 3]' \
  -o bfs.dot
```

## Benchmark CLI
Generates a dataset of graphs, runs the selected solvers on each one and writes a CSV report.

```bash
cd backend
make run cmd ARGS="-vert-range 8-16 -density 0.1-0.4 -graphs 500 -solvers held,brute,branching -timeout-on 10s"
make run cmd ARGS="-h"   # every flag of the selected problem
```

### Flags
Shared by every problem:

| Flag | Default | Description |
| --- | --- | --- |
| `-problem` | `hamiltonian` | NP problem to benchmark: `hamiltonian`, `clique` or `pairBetting` (see [Pair betting](#pair-betting)). |
| `-graphs` | `100` | Graphs to generate. `0` skips generation and benchmarks the existing `-graph-output`. |
| `-graph-output` | `benchmark/data/graphs.jsonl` | Dataset the graphs are written to and read from. With `-graphs 0` it can also be a downloaded `.hcp` or `.g6` file, or a directory: see [Downloaded graphs](#downloaded-graphs). |
| `-csv-output` | `benchmark/<problem>-<YYYYMMDD-HHMMSS>.csv` | CSV report. The timestamp keeps runs from overwriting each other. |
| `-cpu-profile` | none | Writes a CPU profile of the run to this file. Read it with `go tool pprof -top bin/cmd <file>`. |

`hamiltonian`:

| Flag | Default | Description |
| --- | --- | --- |
| `-vert-range` | `8-14` | Vertices per graph, as `min-max` or `[min-max]`. At least 3. |
| `-density` | `0.1-0.5` | Edge density range within `(0, 1]`. A graph never gets fewer edges than vertices, so very low densities are raised to that. A `nonHamiltonian` graph gets at least one edge more than its vertices and at most what its two blocks hold, so its density is clamped to that range. |
| `-strategies` | `hamiltonian,random` | Comma separated generators, one drawn per graph with equal odds: `hamiltonian` (plants the cycle `0 → 1 → … → n-1`), `random` (may or may not have a cycle), `nonHamiltonian` (two blocks joined by a cut vertex, labels shuffled: never has a cycle; needs `-vert-range` from 5). The default reproduces the datasets seeded before this flag existed. |
| `-solvers` | `held,brute,branching` | Comma separated: `held` (Held–Karp), `brute` (brute force v2), `branching` (the branching solver: reductions, a line built from a BFS tree, exact window repairs and a full search over the line's Pósa rotations), `branching-debug` (the same solver; with `BRANCHING_STATS` set it prints one JSON line per graph to stderr with what each stage did), `branching-dfs` and `branching-notree` (the branching solver with its first line from a DFS tree, or from no tree at all, to measure what the BFS tree adds; they print stats like `branching-debug`), `posa` (Pósa's rotation-extension with random choices, the community baseline the branching solver is compared against), `reductions` (forced-edge propagation alone: finds a cycle only when the forced edges form one), `pathcover` (a BFS starting line grown by extension, insertion and rotation, from one root), `pathcover-restarts` (the same with up to `-restarts` restarts from other roots), `windows` (a BFS starting line repaired only by exact searches on windows of at most 20 vertices). The branching solver combines the last four. |
| `-timeout-on` | `1m` | Limit per solver run, e.g. `30s` or `2m`. `0` disables it. |
| `-restarts` | `100` | How many times `branching`, `branching-debug`, `branching-dfs`, `branching-notree` and `pathcover-restarts` may start over from a new root when they get stuck. Other solvers ignore it. |
| `-seed` | `0` | Seeds the generated dataset: the same seed and flags give the same graphs. `0` is unseeded. |
| `-max-vertices` | `0` | Skips graphs with more vertices than this (no row, counted in the final log line). `0` means no limit. On FHCP, `2000` keeps 338 graphs and `3000` keeps 513. |

Paths are relative to `backend/`. `backend/benchmark/` is ignored by git.

### Dataset
One JSON object per line. Each graph draws its vertex count and density from the ranges, and its `type` from `-strategies` (`random` or `hamiltonian` with a 50/50 chance by default). Graphs are stored as bitmaps (same `data` as `POST /api/graph/...?type=bitmap`):
```json
{"id":0,"type":"hamiltonian","vertices":9,"edges":13,"data":[258,21,106,20,42,84,420,320,193]}
```

### Downloaded graphs
With `-graphs 0`, `-graph-output` can also point to graphs from community datasets, which are decoded as bitmaps:

| Extension | Format | Graphs per file | `graph_type` |
| --- | --- | --- | --- |
| `.hcp` | TSPLIB HCP with an `EDGE_LIST` section (TSPLIB `alb*.hcp`, the FHCP Challenge Set) | 1, id `0` | `hcp` |
| `.g6` | graph6, one graph per line (House of Graphs, nauty) | one per non-blank line, ids from `0` | `graph6` |

The FHCP Challenge Set can be downloaded with [`tools/downloadFhcp.sh`](#toolsdownloadfhcpsh).

A directory is walked recursively, and only its `.jsonl`, `.hcp` and `.g6` files are benchmarked. Each `graph_id` is then prefixed with the file's path relative to the directory, e.g. `fhcp/graph1.hcp:0` or `gen.jsonl:3`, so ids stay unique. A file that fails to decode stops the run.

```bash
make run cmd ARGS="-graphs 0 -graph-output benchmark/data/fhcp -solvers branching -timeout-on 30s"
```

Held–Karp rejects graphs over 28 vertices and brute force won't finish on large ones, so pick `-solvers` to match the graph sizes. Generating (`-graphs` above 0) into a `.hcp` or `.g6` file or a directory is refused, so downloads are never overwritten.

### Report
```csv
graph_id,graph_type,solver_type,solver_time_ns,is_hamiltonian
0,hamiltonian,heldKarp,6839,true
0,hamiltonian,brute,990,true
0,hamiltonian,branchingSolver,24468,true
```
- `solver_type`: `heldKarp`, `brute`, `branchingSolver`, `branchingDebug`, `branchingDfs`, `branchingNoTree`, `posa`, `reductions`, `pathCover`, `pathCoverRestarts` or `windows`.
- `solver_time_ns`: nanoseconds, for the whole solver call.
- `is_hamiltonian`: for every solver but `heldKarp` and `brute`, `false` means no cycle was found, not that none exists (the solver can also prove "none", but this CSV only holds the bool).

Runs that fail get no row and are logged instead: a timeout, or Held–Karp on a graph with more than 28 vertices.

Any CSV tool can read the report. We recommend [duckdb](https://duckdb.org/), which queries the files directly:
```bash
duckdb -c "select solver_type, graph_type, count(*), avg(solver_time_ns)/1e6 as avg_ms from 'benchmark/hamiltonian-*.csv' group by all"
```

## Scripts
Run them from the project root.

### `tools/downloadFhcp.sh`
Downloads the [FHCP Challenge Set](https://sites.flinders.edu.au/flinders-hamiltonian-cycle-project/fhcp-challenge-set/) (1001 `.hcp` graphs, all Hamiltonian) and its solutions. Needs `curl` and `7z`.

```bash
tools/downloadFhcp.sh                  # -> backend/benchmark/data/fhcp, solutions in backend/benchmark/data/fhcp-solutions
tools/downloadFhcp.sh path/to/folder   # somewhere else; solutions in path/to/folder-solutions
```

### `tools/fhcpMeta.sh`
Writes one row per FHCP graph (`graph_id,vertices,edges,min_degree,max_degree`, with `graph_id` spelled as in the benchmark report), so results can be grouped by size or degree.

```bash
tools/fhcpMeta.sh                      # backend/benchmark/data/fhcp -> backend/benchmark/data/fhcp-meta.csv
tools/fhcpMeta.sh path/to/fhcp out.csv
duckdb -c "select min_degree, max_degree, count(*), sum(is_hamiltonian::int) as found
           from 'backend/benchmark/runs/step6-fhcpfull.csv' join 'backend/benchmark/data/fhcp-meta.csv' using (graph_id) group by all"
```

### Pair betting
`-problem pairBetting` benchmarks the pair betting auctioneer problem: is there a subset of orders whose revenue covers the payout in every finishing order of the candidates and leaves a profit of at least the target? The shared flags keep their names: `-graphs` is the number of instances and `-graph-output` their dataset.

```bash
make run cmd ARGS="-problem pairBetting -candidates 3-6 -orders 6-14 -target 1 -graphs 200 -timeout-on 30s"
```

| Flag | Default | Description |
| --- | --- | --- |
| `-candidates` | `3-6` | Candidates per instance, as `min-max` or `[min-max]`. At least 2. |
| `-orders` | `6-12` | Orders per instance, as `min-max` or `[min-max]`. At least 2. |
| `-target` | `1` | Minimum risk-free profit, within `(0, 10]`. Stored in every generated record. |
| `-solvers` | `bf,greedy` | Comma separated: `bf` (brute force v1), `greedy` (cycle greedy v1: takes disjoint cycles of 2 and 3 bets, most profitable first, until they reach the target). |
| `-timeout-on` | `1m` | Limit per solver run, e.g. `30s` or `2m`. `0` disables it. |
| `-seed` | `0` | Seeds the generated dataset: the same seed and flags give the same instances. `0` is unseeded. |

Each instance draws its candidate and order counts from the ranges, and is `random` or `profitable` (a cycle of bets planted so that a profit of at least the target exists) with a 50/50 chance. Prices are in cents and quantities in `[1, 10]`. One JSON object per line:
```json
{"id":0,"type":"profitable","target":1,"instance":{"candidates":3,"orders":[{"first":2,"second":0,"price":0.74,"quantity":5}]}}
```
With `-graphs 0`, `-graph-output` can also be a directory, whose `.jsonl` files are benchmarked with ids prefixed by their relative path. Every instance is solved with the `target` in its record, not the `-target` flag.

```csv
instance_id,instance_type,candidates,orders,target,solver_type,solver_time_ns,has_profit
2,profitable,4,11,1,bruteForce,160682,true
2,profitable,4,11,1,cycleGreedy,3617,false
```
- `solver_type`: `bruteForce` or `cycleGreedy`.
- `has_profit`: for `cycleGreedy`, `false` means no profitable set of cycles was found, not that none exists. It never says `true` when brute force says `false`.

Brute force rejects instances with more than 20 candidates or 63 orders, and enumerates n! orders times 2^m subsets, so keep both small. Rejected and timed-out runs get no row and are logged instead.

## Scripts
Run them from the project root with the server running. They need [hurl](https://hurl.dev/), `jq >= 1.7` and Graphviz (`dot`).

### `scripts/generateGraphs.sh`
Generates graphs into `graphs/<n>/` (`graph.json`, `graph_data.json`, `graph.dot` and `graph.png`), with 3 to 102 vertices each.

### `tools/runFinal.sh`
The final comparison: every Hamiltonian solver on the default and sparse datasets (10 s) and on the whole FHCP set (30 s), one process per solver, in parallel. Results, stats lines and logs go to `backend/benchmark/runs/final-<date>/`.

```bash
tools/runFinal.sh                      # 100 restarts
RESTARTS=1000 tools/runFinal.sh        # another count
```

### `tools/testBranching.sh`
Runs `go vet` and the tests of the branching solver, the BFS tree, the drawers and the Hamiltonian benchmark CLI.

```bash
tools/testBranching.sh                 # -short: small graphs only, 60 s limit
tools/testBranching.sh --full          # every test, including large graphs and many random trials
tools/testBranching.sh -run TestValid -v   # extra flags go to go test
```
