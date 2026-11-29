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

### `POST /api/graph`
Generates a random undirected graph.

Request body:
```json
{
  "verts": 5,
  "edges": 7,
  "dfm": 0.5
}
```
- `verts`: number of vertices (at least 1).
- `edges`: number of edges. Must be `>= verts` and `<= verts * (verts - 1) / 2`.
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
curl -X POST http://localhost:5461/api/graph \
  -H "Content-Type: application/json" \
  -d '{"verts": 5, "edges": 7, "dfm": 0.5}'
```

### `POST /api/graph/:graphType/mermaid`
Converts a graph into a [Mermaid](https://mermaid.js.org/) diagram.

- `:graphType`: `0` (matrix) or `1` (list), i.e. the `kind` returned by `/api/graph`.
- Body: the `data` field returned by `/api/graph` (max 32 MiB). The graph must be undirected (symmetric), with weights `> 0` and no self loops; a matrix must be square.

Response:
```json
{
  "mermaid": "graph ..."
}
```

Example:
```bash
curl -X POST http://localhost:5461/api/graph/1/mermaid \
  -H "Content-Type: application/json" \
  -d '[{"1": 3.5}, {"0": 3.5}]'
```

### Placeholders
These are not implemented yet and return `501 Not Implemented`:
- `GET /api/alg/1`
- `GET /api/alg/2`
- `GET /api/alg/3`

You can stop the server by pressing `ctrl + c`.
