# 3. Held–Karp (`heldKarp/v1.go`)

Exacto. Programación dinámica sobre subconjuntos de vértices (Held y Karp, 1962; Bellman, 1962). Acepta hasta
`MAX_VERTICES = 28` vértices: la tabla ocupa 2ⁿ⁻¹ palabras de 4 bytes, unos 512 MB con 28.

## La tabla

El vértice 0 es el inicio fijo, así que los subconjuntos solo cubren 1..n−1, guardados como el bit v−1.

> `ends[mask]` tiene un bit por cada vértice v de `mask` tal que algún camino sale de 0, visita exactamente los
> vértices de `mask` y termina en v.

La versión de libro guarda un booleano por par (subconjunto, último vértice): 2ⁿ·n celdas y O(n²·2ⁿ) tiempo. Aquí los
n posibles finales de un subconjunto caben en una sola palabra, y la pregunta "¿algún final de `mask \ {v}` es vecino
de v?" es un solo `&`.

```go
for mask := uint32(1); mask <= full; mask++ {
	// ... ctx cada 2^16 máscaras
	var set uint32
	for rest := mask; rest != 0; rest &= rest - 1 {
		v := uint32(bits.TrailingZeros32(rest))
		bit := uint32(1) << v

		prev := mask ^ bit
		if prev == 0 {
			set |= start & bit // camino 0 → v
		} else if ends[prev]&adj[v] != 0 {
			set |= bit
		}
	}
	ends[mask] = set
}

return ends[full]&start != 0, nil
```

- `adj[i]`: vecinos del vértice i+1 entre 1..n−1, ya corridos un bit para que coincidan con la máscara.
- `start`: vecinos del vértice 0.
- Hay ciclo si algún final del subconjunto completo toca al 0.

## Costo

| Caso | Cota | Por qué |
| --- | --- | --- |
| Siempre | Θ(n · 2ⁿ) tiempo | 2ⁿ⁻¹ máscaras, y por cada una se recorren sus bits (hasta n−1) con O(1) cada uno |
| Memoria | Θ(2ⁿ) | una palabra por subconjunto |

No hay mejor caso distinto: la tabla se llena entera aunque el grafo sea un ciclo. Por eso en grafos ralos y chicos
la fuerza bruta le gana (ver el informe, sección de exactos).

## La versión dentro de `windows`

`windows/core/heldKarp.go` es la misma idea para **caminos** con inicio fijo en una ventana de ≤ 20 vértices: solo
llena máscaras que contienen el inicio, reconstruye el camino recorriendo la tabla hacia atrás y reutiliza la tabla
entre llamadas. Ver [07-Windows.md](07-Windows.md).
