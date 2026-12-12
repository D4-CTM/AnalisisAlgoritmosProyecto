# 7. Windows (`windows/core`)

Cuando los movimientos baratos se traban, corta una **ventana** chica (≤ 20 vértices) alrededor del problema y la
resuelve de forma exacta con los algoritmos de [02](02-BruteForce.md) y [03](03-HeldKarp.md), adaptados a caminos. El
camino encontrado reemplaza el tramo de línea de donde salió.

## Los límites (`windowGraph.go`)

```go
const MaxDfsWindow = 12      // hasta aquí, backtracking
const MaxHeldKarpWindow = 20 // hasta aquí, Held–Karp; más grande no se busca
```

El tope de 20 sale de Held–Karp: una palabra por subconjunto, 2²⁰ palabras de 4 bytes = 4 MB por tabla.

## `Window` (`window.go`)

Para cada pieza, `placePiece` arma su ventana:

1. **Dónde se engancha:** el primer vecino en la línea de sus extremos (si no, de sus vértices internos).
2. **La ventana:** la mitad del espacio va a un tramo de línea centrado ahí (`centredStretch`); otras piezas que tocan
   ese tramo entran mientras quepan; con lo que sobra el tramo crece.
3. **La búsqueda:** un camino por todos los vértices de la ventana entre los dos extremos del tramo. Si el tramo toca
   la cabeza o la cola de la línea, ese extremo puede moverse.
4. **El reemplazo:** `SpliceLine(lo, hi, path)`. La línea crece en todas las piezas que tenía la ventana.

```go
for p := range s.Pieces {
	// ...
	if placePiece(s, p, MaxHeldKarpWindow) {
		s.Moved("window")
		return true
	}
}
```

## `CloseWindow` (`closeWindow.go`)

Para una línea completa cuyos extremos no se tocan. La ventana son el primer y el último tramo de la línea (≤ 20
juntos), que el ciclo puede reordenar libremente. Busca un camino por ellos que empiece junto a la cola del tramo del
medio y termine junto a su cabeza: medio + camino es un ciclo hamiltoniano.

## El grafo de la ventana

```go
type windowGraph struct {
	vertices []uint32 // vértice local i = vertices[i]
	adj      []uint32 // máscara de vecinos locales
}
```

- **`keepsChain`:** un vértice interno de una pieza solo puede ir a sus dos vecinos de pieza. Así la búsqueda no
  rompe piezas y tiene muchos menos caminos que probar.
- **`WindowPath`** busca y traduce a etiquetas del grafo. Si la búsqueda falla, guarda la ventana en
  `FailedWindows` (clave: vértices, extremos permitidos y qué vértices son internos de pieza). Como las aristas no
  cambian mientras se construye, la misma búsqueda fallaría otra vez y se salta.
- **`hamiltonianPath`** decide: `stranded` primero; ≤ 12 vértices → `pathDfs`; si no → `heldKarp`.

### `pathDfs` (`pathDfs.go`)

Backtracking como la fuerza bruta, pero con una poda antes de cada paso:

```go
func stranded(w windowGraph, full, visited uint32, cur int, ends uint32) bool {
	open := full&^visited | 1<<cur
	for rest := full &^ visited; rest != 0; rest &= rest - 1 {
		v := bits.TrailingZeros32(rest)
		need := 2
		if ends&(1<<v) != 0 {
			need = 1
		}
		if bits.OnesCount32(w.adj[v]&open) < need {
			return true
		}
	}
	return false
}
```

Un vértice sin visitar necesita dos formas de entrar y salir (una si puede ser el final). Si ya no las tiene, la rama
muere.

### `heldKarp` (`heldKarp.go`)

La tabla de [03](03-HeldKarp.md) para caminos desde el local 0: solo se llenan las máscaras que contienen el inicio
(`mask += 2`), las tablas se reutilizan con un `sync.Pool`, y `rebuildPath` saca el camino recorriendo la tabla hacia
atrás.

## Costo

Sea C el costo de una búsqueda exacta, una constante porque la ventana tiene tamaño fijo:

| Búsqueda | Peor caso |
| --- | --- |
| Held–Karp, k = 20 | ≈ 2¹⁹ · 20 ≈ 10⁷ pasos |
| Backtracking, k = 12 | ≈ e · 11! · 12 ≈ 1.3 · 10⁹ pasos |

El backtracking es el que fija C: con 12 vértices su peor caso es mayor que el de Held–Karp con 20. En la práctica la
poda y `keepsChain` lo dejan muy por debajo.

| Función | Cota por llamada | Veces por intento |
| --- | --- | --- |
| `Window` | O(n(n/w + Δ) + P·C), P = piezas: buscar dónde se engancha cada pieza recorre los vecinos de sus vértices | ≤ n + 1 |
| `CloseWindow` | O(n + C) | ≤ n + 1 |

## El solver (`solver.go`)

```go
for ctx.Err() == nil && !s.CloseIfDone() &&
	(pathcover.BfsLine(s) || CloseWindow(s) || Window(s)) {
}
```

Solo línea BFS y ventanas, sin reinicios, para medir qué aportan solas.

## Qué le falta (y lo junta el branching)

Repara localmente, pero no sabe armar una línea larga: necesita que otra etapa ya haya hecho casi todo el trabajo.
