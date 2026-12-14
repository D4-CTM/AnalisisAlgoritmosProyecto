# Datos del informe: apuestas por pares (pair betting)

Todo número sale de un CSV de esta carpeta. Los crudos se rehacen con `tools/runPairBetting.sh`, los CSV de resumen
con `duckdb < docs/benchmark/pairBetting/queries.sql` y las gráficas con
`python3 docs/benchmark/pairBetting/charts.py docs/benchmark/pairBetting` (necesita `magick` para los PNG), todo
desde la raíz del repo.

## Crudos

`raw/pairBetting<Nivel>.jsonl` es el conjunto de instancias (semilla fija, así que se regenera igual) y
`raw/pairBetting<Nivel>.csv` el resultado de `bruteForce` (exacto) y `cycleGreedy` (heurístico) sobre él, con un
objetivo de ganancia de 1. La mitad de las instancias, en promedio, tiene una ganancia plantada (`profitable`) y la otra
mitad es aleatoria (`random`).

| Nivel | Instancias | Candidatos | Órdenes | Semilla | Límite por corrida |
| --- | --- | --- | --- | --- | --- |
| Default | 200 | 3–6 | 6–12 | 1 | 1 min |
| Hard | 100 | 6–8 | 14–18 | 2 | 1 min |
| Scaling | 60 | 8–10 | 18–24 | 3 | 1 min |
| Stress | 30 | 10–11 | 24–26 | 4 | 2 min |

Formato de cada CSV crudo: `instance_id, instance_type, candidates, orders, target, solver_type, solver_time_ns,
has_profit`. Ninguna corrida pasó su límite, así que cada instancia tiene una fila por solver. Los tiempos cambian
entre corridas; las instancias no.

## Resúmenes y gráficas

| Archivo | Qué muestra |
| --- | --- |
| `summary.csv` | por nivel: ganancias encontradas, tiempos y la aceleración mediana de `cycleGreedy` |
| `time-by-orders.csv`, `time-by-orders.png` | tiempo mediano por número de órdenes; la fuerza bruta separada por su respuesta |
| `found-by-type.csv`, `greedy-found-pct.png` | % de las ganancias que encuentra `cycleGreedy`, por nivel y tipo de instancia |
| `found-by-type.csv`, `outcomes-by-tier.png` | por nivel: ambos encuentran la ganancia, solo la fuerza bruta, o no hay ninguna |

`cycleGreedy` no da falsos positivos: `queries.sql` lo comprueba y la cuenta da 0. En Stress hay pocas instancias
(13 plantadas, 9 aleatorias con ganancia), así que su 100% en aleatorias pesa poco.
