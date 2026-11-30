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
| `PUT` | `/api/graph/:graphType/hamiltonian` | Check whether a graph has a Hamiltonian cycle. |
| `PUT` | `/api/graph/:graphType/mermaid` | Convert a graph into a Mermaid diagram. |
| `PUT` | `/api/graph/:graphType/dot` | Convert a graph into a Graphviz `.dot` file. |
| `GET` | `/api/alg/2`, `/api/alg/3` | Placeholders. |

Invalid input returns `400` with `{"error": "..."}`.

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
- `dfm` (Density For Matrix): if the graph's density (`2 * edges / (verts * (verts - 1))`) is greater than `dfm`, an adjacency matrix is used; otherwise an adjacency list. Must be `>= 0`.

Response:
```json
{
  "kind": 0,
  "data": [ ... ]
}
```
- `kind`: `0` = adjacency matrix, `1` = adjacency list.
- `data`: the graph itself. For a matrix it is a flat, row-major `[]float32`; for a list it is a `[]map[uint32]float32` (one map of `neighbor: weight` per vertex).

Example:
```bash
curl -X POST http://localhost:5461/api/graph/random \
  -H "Content-Type: application/json" \
  -d '{"verts": 5, "edges": 7, "dfm": 0.5}'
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

- `:graphType`: `0` (matrix) or `1` (list), i.e. the `kind` returned by the generator.
- Body: the `data` field returned by the generator (max 32 MiB). The graph must be undirected (symmetric), with weights `> 0` and no self loops; a matrix must be square.

### `PUT /api/graph/:graphType/hamiltonian`
Checks whether the graph has a Hamiltonian cycle (a cycle visiting every vertex exactly once). The graph needs at least 3 vertices.

Response:
```json
{
  "isHamiltonian": true
}
```

Example:
```bash
curl -X PUT http://localhost:5461/api/graph/1/hamiltonian \
  -H "Content-Type: application/json" \
  -d '[{"1": 1, "2": 1}, {"0": 1, "2": 1}, {"0": 1, "1": 1}]'
```

### `PUT /api/graph/:graphType/mermaid`
Converts a graph into a [Mermaid](https://mermaid.js.org/) diagram.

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
Converts a graph into a [Graphviz](https://graphviz.org/) DOT file, returned as a `graph.dot` download (`text/vnd.graphviz`). Edge weights are shown as labels.

Example:
```bash
curl -X PUT http://localhost:5461/api/graph/1/dot \
  -H "Content-Type: application/json" \
  -d '[{"1": 3.5}, {"0": 3.5}]' \
  -o graph.dot
dot -Tpng -o graph.png graph.dot
```

### Placeholders
These are not implemented yet and return `501 Not Implemented`:
- `GET /api/alg/2`
- `GET /api/alg/3`

You can stop the server by pressing `ctrl + c`.
