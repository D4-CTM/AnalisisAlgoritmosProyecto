# Analisis de Algoritmos proyecto Grupo \#1

> [!IMPORTANT]
> As a prerequisite Golang must be installed in the system.

How to run:
```bash
cd backend
go mod tidy
# This will take some seconds the first time as it will fetch the gin dependency.
go run .
```

By default it runs on `http://localhost:5461`.

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/api/graph/random` | Generate a random connected graph. |
| `POST` | `/api/graph/hamiltonian` | Generate a graph guaranteed to have a Hamiltonian cycle. |
| `PUT` | `/api/graph/:graphType/hamiltonian[/:version]` | Check whether a graph has a Hamiltonian cycle and how long it took. |
| `PUT` | `/api/graph/:graphType/mermaid` | Convert a graph into a Mermaid diagram. |
| `PUT` | `/api/graph/:graphType/dot` | Convert a graph into a Graphviz `.dot` file. |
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

### `POST /api/graph/random`
Generates a random undirected **connected** graph: there is a path between every pair of vertices, so no vertex or group of vertices is left apart from the rest.
There is no guarantee the graph is Hamiltonian. It's built from a random spanning tree (`verts - 1` edges), then the remaining edges are added at random.

Request body:
```json
{
  "verts": 5,
  "edges": 7,
  "dfm": 0.5
}
```
- `verts`: number of vertices (at least 2).
- `edges`: number of edges. Must be `>= verts - 1` and `<= verts * (verts - 1) / 2`.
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

### `POST /api/graph/hamiltonian`
Same request and response as `/api/graph/random`, but the graph is guaranteed to have a Hamiltonian cycle: every vertex is first placed on the cycle `0 -> 1 -> ... -> n-1 -> 0`, then the remaining edges are added at random.

- `verts`: at least 3.
- `edges`: must be `>= verts` and `<= verts * (verts - 1) / 2`.

Example:
```bash
curl -X POST http://localhost:5461/api/graph/hamiltonian \
  -H "Content-Type: application/json" \
  -d '{"verts": 5, "edges": 7, "dfm": 0.5}'
```

### Endpoints that take a graph
The following endpoints all receive a graph produced by one of the generators above:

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
- `duration`: time spent in the solver only (parsing the request and v2's bitmap conversion aren't counted).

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

### `PUT /api/graph/:graphType/mermaid`
Converts a graph into a [Mermaid](https://mermaid.js.org/) diagram. Bitmap edges have no weight label.

Response:
```json
{
  "mermaid": "graph ..."
}
```

Example:
```bash
curl -X PUT http://localhost:5461/api/graph/1/mermaid \
  -H "Content-Type: application/json" \
  -d '[{"1": 3.5}, {"0": 3.5}]'
```

### `PUT /api/graph/:graphType/dot`
Converts a graph into a [Graphviz](https://graphviz.org/) DOT file, returned as a `graph.dot` download (`text/vnd.graphviz`). Edge weights are shown as labels (bitmap edges have none).

Example:
```bash
curl -X PUT http://localhost:5461/api/graph/1/dot \
  -H "Content-Type: application/json" \
  -d '[{"1": 3.5}, {"0": 3.5}]' \
  -o graph.dot
dot -Tpng -o graph.png graph.dot
```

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
