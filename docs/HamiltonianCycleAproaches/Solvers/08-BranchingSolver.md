# 8. Branching solver (`branchingSolver`)

Junta todo lo anterior sobre un solo `State`: primero las reducciones, después la construcción con los movimientos del
path cover y las ventanas, y reinicios desde otras raíces cuando se traba. Cada pieza tapa una falla de otra:

| Pieza | Viene de | Qué tapa |
| --- | --- | --- |
| `Propagate` | [06](06-Reductions.md) | prueba el "no"; fija las aristas forzadas antes de construir |
| `BfsLine` | [05](05-PathCover.md) | un inicio con piezas largas y cerca de la línea, en vez del azar de Pósa |
| `Extend`, `Take`, `Rotate` | [05](05-PathCover.md) | crecer barato |
| `Window`, `CloseWindow` | [07](07-Windows.md) | piezas que ningún movimiento de un paso encaja |
| `CloseRotations` | este archivo | líneas completas que `Rotate` no cierra |
| `Restart` | [01](01-State.md) | una mala raíz |

## Flujo (`v1.go`)

```go
func solve(ctx context.Context, s *pathcover.State, start func(*pathcover.State) bool, restarts int) error {
	if err := reductions.Reduce(ctx, s); err != nil || s.Status != pathcover.NotFound {
		return err
	}
	return build(ctx, s, start, restarts)
}
```

```go
for try := 0; ; try++ {
	for ctx.Err() == nil && !s.CloseIfDone() && s.Status == pathcover.NotFound &&
		(start(s) ||                     // la primera línea y piezas, una vez por intento
			pathcover.Extend(s) ||           // agregar una pieza en un extremo
			pathcover.Take(s) ||             // meter un tramo de pieza entre dos vértices de la línea
			windows.CloseWindow(s) ||        // búsqueda exacta para cerrar una línea completa
			pathcover.Rotate(s) ||           // rotación de Pósa: misma línea, extremo nuevo
			pathcover.CloseRotations(s) ||   // todas las rotaciones de una línea completa
			windows.Window(s)) {             // búsqueda exacta para encajar una pieza
	}
	if ctx.Err() != nil || s.Status != pathcover.NotFound || try >= restarts {
		return ctx.Err()
	}
	s.Restart()
}
```

- **El `||` corta en el primero que avanza.** Después de cualquier avance se vuelve a empezar por el más barato: si
  `Extend` avanza, se prueba `Extend` otra vez; si falla y `Take` avanza, vuelve a `Extend`, y así.
- **Una pasada termina** cuando el ciclo se cerró, se acabó el tiempo o ninguna etapa avanzó.
- **Entonces se reinicia** desde una raíz sorteada con la semilla, hasta `RESTARTS = 100` veces. Lo que se aprendió
  del grafo (aristas quitadas, ventanas fallidas) se queda.
- **`CloseWindow` y `CloseRotations`** solo hacen algo con la línea completa (`len(Pieces) == 0`); antes devuelven
  `false` al instante.
- Antes de cada pasada `CloseIfDone` revisa si la línea ya cierra.

## `CloseRotations` (`pathCover/core/closeRotations.go`)

`Rotate` da un solo camino de rotaciones, voraz. `CloseRotations` busca **todas**: un BFS sobre las líneas que se
alcanzan rotando cualquiera de los dos extremos, hasta que una tenga sus extremos unidos.

```go
for l := range rotations(s, s.Line) {
	if s.HasEdge(l[0], l[len(l)-1]) {
		s.Line = l
		s.Reindex()
		// ...
		return true
	}
}
```

- Dos líneas con el mismo par de extremos tienen las mismas opciones de cierre, así que cada par se visita una vez:
  `seen` es un bitset de n² bits indexado por `endsKey(a, b)`.
- A lo más n²/2 pares, cada uno con una línea de n vértices: O(n³) tiempo y, en el peor caso, O(n³) palabras en la
  cola.
- Corre después de `Rotate`: solo cuando la búsqueda voraz se agotó.

## Variantes (`debug.go`)

Mismo `build`, distinto `start`:

| Versión | `start` | Para qué |
| --- | --- | --- |
| `v1` | `BfsLine` | la versión final |
| `debug_v1` | `BfsLine` | igual, imprime estadísticas por grafo (`BRANCHING_STATS`) |
| `dfs` | `DfsLine` | medir qué aporta el árbol BFS frente a uno DFS |
| `notree` | ninguno (cada vértice es su pieza) | medir qué aporta tener un árbol |

## Costo

Con R = 100 reinicios y C el costo de una búsqueda exacta ([07](07-Windows.md)):

T(n) = Θ(n²/w + m) + O((n + m)(n/w + Δ)) + (R + 1) · T_intento

T_intento = O(n²(n²/w + m + nΔ)) [take] + O(n²(n + Δ(n/w + Δ))) [rotate] + O(n³) [closeRotations]
          + O(n²(n/w + Δ) + nPC) [window] + O(n² + nC) [closeWindow]

| Caso | Cota |
| --- | --- |
| General | O(n⁴) por intento |
| Grado acotado | O(n⁴/w + n³ + n²C) por intento |
| Mejor | Θ(n²/w + m): leer el grafo (por ejemplo, un ciclo Cₙ: propagate lo cierra) |

Las pasadas son O(n²) por intento porque cada una termina con un avance y los avances están acotados: la línea crece a
lo más n veces y entre dos crecimientos hay a lo más n rotaciones.

Es polinomial, pero heurístico: `NotFound` no significa que no haya ciclo. Solo `ProvenNone`, que viene de
`Propagate`, lo prueba.
