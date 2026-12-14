# Datos del informe: ciclo hamiltoniano

Todo número del informe sale de un CSV de esta carpeta. Los CSV de resumen se rehacen desde los crudos con
`duckdb < docs/benchmark/hamiltonianCycle/queries.sql` y las gráficas con
`python3 docs/benchmark/hamiltonianCycle/charts.py docs/benchmark/hamiltonianCycle` (necesita `magick` para los PNG),
ambos desde la raíz del repo.

## Crudos

| Carpeta | Qué tiene | De dónde sale |
| --- | --- | --- |
| `exactSolvers/raw/` | `brute` y `held` en `default` y `sparse` | corrida final, `backend/benchmark/runs/final-2026-12-12_021246/` |
| `exactSolvers/raw/` | `brute-window` y `held-window` (las búsquedas de las ventanas sobre el grafo completo) en `default` y `sparse`; `held-window` solo los grafos de hasta 20 vértices | `backend/benchmark/runs/window-exact-2026-12-13/` |
| `rawAproximations/raw/` | `posa`, `pathcover`, `pathcover-restarts`, `reductions`, `windows` en los tres conjuntos | corrida final |
| `branchingSolver/raw/` | `branching-debug` (v1 con estadísticas), `branching-dfs`, `branching-notree`, CSV + estadísticas por grafo | corrida final |
| `branchingSolver/evolution/` | corridas de cada paso del desarrollo y de las variantes | `backend/benchmark/runs/` (2026-12-10 y 11) |
| `branchingSolver/fhcp-meta.csv` | vértices, aristas y grado mínimo/máximo de cada grafo FHCP | `tools/fhcpMeta.sh` |

Formato de cada CSV crudo: `graph_id, graph_type, solver_type, solver_time_ns, is_hamiltonian`. Un grafo que pasó los
30 s no tiene fila (timeout). `is_hamiltonian` es `true` solo cuando el solver encontró el ciclo.

## Resúmenes y gráficas

| Archivo | Sección del informe |
| --- | --- |
| `exactSolvers/exact-summary.csv`, `exact-time-by-n.csv`, `exact-time-by-n.png` | 3.1.1, Figura 1 |
| `rawAproximations/summary-all-solvers.csv`, `found-pct.png` | 3.1.2, Figura 2 |
| `branchingSolver/fhcp2000-evolution.csv`, `fhcp2000-evolution.png` | 5.3, Figura 3 |
| `branchingSolver/variants-vs-base.csv` | 5.3, variantes |
| `branchingSolver/fhcp-by-kind.csv`, `fhcp-by-kind.png` | 5.4, Figura 4 |
| `branchingSolver/fhcp-by-size.csv`, `fhcp-tree-by-size.png` | 5.4, Figura 5 |
| `branchingSolver/fhcp-branching-vs-parts.csv` | 5.4 |
| `branchingSolver/stats-status.csv`, `stats-closed-by.csv`, `stats-restarts-fhcp.csv` | 3.1.2, 4.1.5, 5.4 |
