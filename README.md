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

By default the API runs on `http://localhost:5461`.

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/api/graph/:creationStrategy` | Generate a graph: `random` or `hamiltonian`. |
| `PUT` | `/api/graph/decode/:format` | Decode a downloaded graph: `hcp` or `graph6`. |
| `PUT` | `/api/graph/:graphType/hamiltonian[/:version]` | Check whether a graph has a Hamiltonian cycle and how long it took. |
| `PUT` | `/api/graph/:graphType/drawer/:format` | Draw a graph: `mermaid` or `dot`. |
| `PUT` | `/api/graph/:graphType/bfs/drawer/:format` | Draw the graph's BFS tree: `mermaid` or `dot`. |
| `GET` | `/api/alg/2`, `/api/alg/3` | Placeholders. |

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
> Handle bitmaps with tools that keep 64-bit integers, such as Go, Python, `curl` or `jq >= 1.7`.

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
make run cmd ARGS="-vert-range 8-16 -density 0.1-0.4 -graphs 500 -solvers held,brute,branch -timeout-on 10s"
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
| `-density` | `0.1-0.5` | Edge density range within `(0, 1]`. A graph never gets fewer edges than vertices, so very low densities are raised to that. |
| `-solvers` | `held,brute,branch` | Comma separated: `held` (Held–Karp), `brute` (brute force v2), `branch` (branch & prune v1, rooted at vertex 0), `branchDebug` (the same solver with its statistics and trace, see below), `shift` (branch shift v1, a DFS line from vertex 0), `shiftDebug` (the same solver with its statistics, see below), `shift2` (branch shift v2: v1 plus window repair), `shift2Debug` (the same solver with its statistics), `shift3` (branch shift v3: v2 that first splits the graph at its 2-vertex cuts), `shift3Debug` (the same solver with its statistics), `shift4` (branch shift v4: v3 on a Warnsdorff DFS tree, whose line starts longer), `shift4Debug` (the same solver with its statistics), `shift5` (branch shift v5: the tree's branches merged as free lines), `shift5Debug` (the same solver with its statistics), `shift6` (branch shift v6: v5 after deleting the edges no cycle can use), `shift6Debug` (the same solver with its statistics), `shift8` (branch shift v8, the simplified one: propagation, cuts and free lines, with no exact search), `shift8Debug` (the same solver with its statistics). |
| `-timeout-on` | `1m` | Limit per solver run, e.g. `30s` or `2m`. `0` disables it. |
| `-seed` | `0` | Seeds the generated dataset: the same seed and flags give the same graphs. `0` is unseeded. |

Paths are relative to `backend/`. `backend/benchmark/` is ignored by git.

### Dataset
One JSON object per line. Each graph draws its vertex count and density from the ranges, and is `random` or `hamiltonian` with a 50/50 chance. Graphs are stored as bitmaps (same `data` as `POST /api/graph/...?type=bitmap`):
```json
{"id":0,"type":"hamiltonian","vertices":9,"edges":13,"data":[258,21,106,20,42,84,420,320,193]}
```

### Downloaded graphs
With `-graphs 0`, `-graph-output` can also point to graphs from community datasets, which are decoded as bitmaps:

| Extension | Format | Graphs per file | `graph_type` |
| --- | --- | --- | --- |
| `.hcp` | TSPLIB HCP with an `EDGE_LIST` section (TSPLIB `alb*.hcp`, the FHCP Challenge Set) | 1, id `0` | `hcp` |
| `.g6` | graph6, one graph per line (House of Graphs, nauty) | one per non-blank line, ids from `0` | `graph6` |

A directory is walked recursively, and only its `.jsonl`, `.hcp` and `.g6` files are benchmarked. Each `graph_id` is then prefixed with the file's path relative to the directory, e.g. `fhcp/graph1.hcp:0` or `gen.jsonl:3`, so ids stay unique. A file that fails to decode stops the run.

```bash
make run cmd ARGS="-graphs 0 -graph-output benchmark/data/fhcp -solvers branch -timeout-on 30s"
```

Held–Karp rejects graphs over 28 vertices and brute force won't finish on large ones, so pick `-solvers` to match the graph sizes. Generating (`-graphs` above 0) into a `.hcp` or `.g6` file or a directory is refused, so downloads are never overwritten.

### Report
```csv
graph_id,graph_type,solver_type,solver_time_ns,is_hamiltonian
0,hamiltonian,heldKarp,6839,true
0,hamiltonian,brute,990,true
0,hamiltonian,branch,24468,true
```
- `solver_type`: `heldKarp`, `brute`, `branch`, `branchDebug`, `branchShift` or `branchShiftDebug`.
- `solver_time_ns`: nanoseconds, for the whole solver call.
- `is_hamiltonian`: for `branch`, `branchDebug`, `branchShift` and `branchShiftDebug`, `false` means no cycle was found, not that none exists.

Runs that fail get no row and are logged instead: a timeout, or Held–Karp on a graph with more than 28 vertices.

The CSV can be queried directly with [duckdb](https://duckdb.org/):
```bash
duckdb -c "select solver_type, graph_type, count(*), avg(solver_time_ns)/1e6 as avg_ms from 'benchmark/hamiltonian-*.csv' group by all"
```

### `branchDebug` statistics
`branch` runs the dispatcher's default version, `v1` (`FinalV1`), which never counts nor traces. `branchDebug` runs `debug_v1` (`DebugV1`): the same search, with the same answers, plus the statistics and trace below. `tools/scripts/branchStats.sh` uses it.

With the `BRANCH_PRUNE_STATS` environment variable set, every `branchDebug` run also prints one JSON line to stderr: where it stopped (`prune`, `repair` or `done`), the line and the pieces `prune` left, and how much `repair` did (lines reached, tries planned and started, shapes seen, and `seen_resets`: how often its set of shapes filled up and was emptied). It also holds totals of what repeats (copies, rotations tried, lines dropped for their pair of ends or their shape), how much the forced edges fixed (`forced`, `dropped`), and three logs: `pass_log` (each pass of the walk), `search_log` (each line search outside `repair`'s moves, with its depth) and `move_log` (each move `repair` applied, with the searches it led to and the depth they closed at). The fields are documented in `backend/lib/solvers/hamiltonian/branchPruner/stats.go`. It's for the CLI only: the counters are shared, so concurrent runs (the web server) would mix them.

```bash
BRANCH_PRUNE_STATS=1 ./bin/cmd -graphs 0 -graph-output benchmark/data/fhcp/graph19.hcp -solvers branchDebug -timeout-on 5s 2>&1 | grep '^{' | jq
```

With `BRANCH_PRUNE_TRACE` set, it also logs to stderr each step as it reaches it (the passes of `prune`, the end of `prune`, each line `repair` tries moves on, the progress of long line searches), together with the heap in use. Unlike the JSON line, the trace is there even when the run is killed mid-way.

### `shiftDebug` statistics
`shift` runs `branchShift`'s `v1`; `shiftDebug` runs `debug_v1` (`DebugV1`): the same walk, with the same answers. `shift2`/`shift2Debug`, `shift3`/`shift3Debug`, `shift4`/`shift4Debug` `shift5`/`shift5Debug` `shift6`/`shift6Debug` and `shift8`/`shift8Debug` are the same pairs for `v2` to `v6` and `v8` (there is no `v7`). With the `BRANCH_SHIFT_STATS` environment variable set, every `shiftDebug`, `shift2Debug`, `shift3Debug`, `shift4Debug`, `shift5Debug`, `shift6Debug` or `shift8Debug` run prints one JSON line to stderr: why it stopped (`closed`, `stuck`, `open` (v5: one line whose ends don't meet), `forced` (v6: the forced edges meet a contradiction, so no cycle), `disconnected`, `cut`, `tough` or `error`), `line_len` (the vertices on the line when it stopped: equal to `vertices` means the line was complete and only the closing failed), and how many passes, takes, hangs, rotations, repairs, closes (v2 to v4) and splits (v3 and v4) it made, the line's length on the fresh DFS (`start_len`), and, from v2 on, why the last repair placed nothing (`untouched`, `too_wide`, `no_path`). v5 adds its lines: how many it started with, had after the P stage and at the end, the merges it made, whether the exact try at the seam closed it and the searches that ran, the sizes of the lines left, and `rotation_closes` (1 when the search over both ends' rotations closed the line). v6 adds `forced_edges` and `removed_edges`: the edges its propagation forced and deleted, over every piece. The fields are documented in `backend/lib/solvers/hamiltonian/branchShift/stats.go`. Like `branchDebug`, it's for the CLI only.

```bash
BRANCH_SHIFT_STATS=1 ./bin/cmd -graphs 0 -graph-output ../docs/benchmark/v1Sparse.jsonl -solvers shiftDebug 2>&1 >/dev/null | grep '^{' > shift-stats.jsonl
duckdb -c "select stop, line_len = vertices as complete, count(*) from 'shift-stats.jsonl' group by all"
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

```bash
./scripts/generateGraphs.sh <count> [random|hamiltonian] [matrix|list|bitmap]

./scripts/generateGraphs.sh 10                     # 10 random graphs, matrix or list picked by dfm
./scripts/generateGraphs.sh 10 hamiltonian bitmap  # 10 Hamiltonian bitmaps
```

### `scripts/check.sh`
Runs the Hamiltonian solver on a generated graph.

```bash
./scripts/check.sh graphs/1/graph.json
```

### Placeholders
These are not implemented yet and return `501 Not Implemented`:
- `GET /api/alg/2`
- `GET /api/alg/3`

You can stop the server by pressing `ctrl + c`.
