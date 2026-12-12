# 6. Reductions (`reductions/core`)

Quita aristas que ningún ciclo hamiltoniano puede usar y marca las que todos usan (aristas **forzadas**). Es lo único
del proyecto, fuera de los exactos, que puede probar que **no** hay ciclo. Las reglas son las de Rubin (1974).

## Las tres reglas (`propagate.go`)

1. Un vértice con exactamente 2 aristas usa las dos: se fuerzan.
2. Un vértice con 2 aristas forzadas no usa ninguna otra: las demás se quitan.
3. La arista que une los dos extremos de un camino forzado que no pasa por todos cerraría un ciclo corto: se quita.

Toda arista quitada es una que ningún ciclo hamiltoniano usa, así que el grafo conserva exactamente sus ciclos. Hay
**contradicción** (no hay ciclo) si un vértice queda con menos de 2 aristas, con 3 forzadas, o si las forzadas cierran
un ciclo corto. Si las forzadas pasan por todos los vértices, son el ciclo.

```go
for len(f.queue) > 0 && !f.failed && !f.closed {
	// ...
	v := f.queue[0]
	f.queue = f.queue[1:]
	f.queued[v] = false

	if f.deg[v] < 2 || f.forcedDeg[v] > 2 {
		f.failed = true
		break
	}
	if f.forcedDeg[v] == 2 && f.deg[v] > 2 { // regla 2
		for _, u := range neighbours(s, v) {
			if !s.Forced[v].Has(u) {
				f.remove(v, u)
			}
		}
	}
	if f.deg[v] == 2 && f.forcedDeg[v] < 2 { // regla 1
		for _, u := range neighbours(s, v) {
			f.force(v, u)
		}
	}
	if f.forcedDeg[v] <= 1 { // regla 3
		f.dropShortClosing(v, f.other[v])
	}
}
```

## La contabilidad (`forcing.go`)

`forcing` se arma en cada llamada y se tira al final:

| Campo | Qué guarda |
| --- | --- |
| `deg`, `forcedDeg` | aristas usables y forzadas de cada vértice |
| `other` | para el extremo de un camino forzado, el otro extremo (un vértice sin forzadas es su propio extremo) |
| `size` | cuántos vértices tiene ese camino, guardado en sus dos extremos |
| `queue`, `queued` | la cola de trabajo; `push` no mete dos veces el mismo vértice |

- **`force(u, v)`:** marca la arista y une los dos caminos forzados: `other` y `size` se actualizan solo en los
  extremos nuevos, O(1). Si u y v ya eran extremos del mismo camino, la arista cierra un ciclo: hamiltoniano si
  `size == n`, contradicción si no.
- **`remove(u, v)`:** quita la arista y baja los grados.
- Las dos meten a u y v otra vez en la cola, porque su situación cambió.

## Ejemplo

Grafo con A–B, A–C, B–C, B–D, B–E, C–E, D–F, E–F.

1. A tiene grado 2 → se fuerzan A–B y A–C. D tiene grado 2 → D–B y D–F. F tiene grado 2 → F–D y F–E.
2. B tiene 2 forzadas (A, D) → se quitan B–C y B–E.
3. C queda con A–C y C–E: grado 2 → se fuerza C–E. Las forzadas forman C–A–B–D–F–E–C, que pasa por los 6: es el ciclo.

## Por qué no es exponencial

Las reglas solo **deducen**; nunca prueban una opción y la deshacen. Cada arista cambia de estado (libre → forzada o
quitada) a lo más una vez, y cada cambio mete dos vértices a la cola, así que entran a lo más n + 2m vértices. Cada
vez que sale uno se recorren sus vecinos, O(n/w + Δ).

| | Cota |
| --- | --- |
| `Propagate` | O((n + m)(n/w + Δ)) |

Si todos los vértices tienen grado ≥ 3 y no hay forzadas, ninguna regla aplica y la llamada solo lee el grafo: es un
no-op. En los grafos chicos del benchmark, en cambio, resuelve sola muchos casos (ver el informe).

## El solver (`solver.go`)

`Reduce` corre `Propagate` una vez (ya llega al punto fijo). `Solve` es `NewState` + `CheckDegrees` + `Reduce`: cierra
solo si las forzadas ya son un ciclo, prueba "no" si una regla lo prueba y si no, se rinde.

## Qué le falta (y lo toman windows y el branching)

No arma nada: si ninguna regla aplica, no avanza. Pero deja el grafo más chico y las forzadas marcadas para las etapas
que sí construyen.
