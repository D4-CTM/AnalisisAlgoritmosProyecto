# 5. Path cover (`pathCover/core`)

Toma la extensión y rotación de Pósa ([04-Posa.md](04-Posa.md)) y les quita el azar: arranca de una línea y piezas
sacadas de un árbol BFS, elige siempre el movimiento que más alarga la línea, y agrega un movimiento nuevo, `Take`, que
mete un tramo de pieza **dentro** de la línea. Sigue sin probar que no hay ciclo.

## La línea inicial: `BfsLine` (`bfsLine.go`, `bfsChains.go`, `structures/bfs/tree.go`)

1. `bfs.Build` arma el árbol BFS desde la raíz (el vértice de mayor grado). Los hijos quedan en el orden en que
   `Adj[v].All()` los entrega, así que el árbol es determinista.
2. `Heights`: para cada vértice, cuántos vértices tiene el camino más largo hacia abajo (1 en una hoja). Recorre el
   orden BFS al revés, así cada hijo se calcula antes que su padre.
3. `LineAndChains`: la **línea** baja por la rama más profunda de la raíz, pasa por la raíz y baja por la segunda: es
   el camino más largo que pasa por la raíz. El resto del árbol se corta en **cadenas**: en cada bifurcación el hijo
   más profundo sigue la cadena y los demás empiezan una nueva (descomposición por caminos largos[^lpd]). Cada cadena
   es una pieza.

```go
func LineAndChains(b *bfs.BfsTree) (line []uint32, chains [][]uint32) {
	heights := Heights(b)
	// ...
	if len(sons) > 0 {
		line = ChainFrom(b, heights, sons[0])
		slices.Reverse(line)
	}
	line = append(line, b.Root)
	if len(sons) > 1 {
		line = append(line, ChainFrom(b, heights, sons[1])...)
	}
	// ...
	for _, v := range b.Order {
		if used[v] {
			continue
		}
		chain := ChainFrom(b, heights, v)
		// ...
		chains = append(chains, chain)
	}
	// ...
}
```

Cada cadena es un camino de verdad en el grafo (padre–hijo es una arista), así que las piezas ya son tramos usables.
Y como el árbol va por niveles, una pieza que cuelga de un nivel tiene vecinos en la línea cerca de ese nivel, que es
lo que `Take` necesita.

`DfsLine` hace lo mismo con un árbol DFS; es la variante `branching-dfs` (ver [08](08-BranchingSolver.md)).

## Los movimientos

### `Extend` (`extend.go`)

Alarga la línea por un extremo con el tramo libre más largo que ese extremo toca: desde el vecino tocado hasta el
extremo más lejano de su pieza. Prueba la cola primero; si no puede, invierte la línea y usa la cabeza.

```go
func longestStretch(s *State, end uint32) (p int32, from, to int, ok bool) {
	best := 0
	for u := range s.Adj[end].All() {
		q := s.PieceOf[u]
		if q == NoIndex {
			continue
		}
		j, last := int(s.Pos[u]), len(s.Pieces[q])-1
		far := last
		if j > last-j {
			far = 0
		}
		if gain := max(far-j, j-far) + 1; gain > best {
			p, from, to, best = q, j, far, gain
		}
	}
	return p, from, to, best > 0
}
```

### `Take` (`take.go`)

Para cada par de vértices consecutivos de la línea, `Line[gap]` y `Line[gap+1]`, busca una pieza cuyo tramo empiece
junto al primero y termine junto al segundo, y lo inserta entre ellos. Se queda con el más largo.

```
línea:  … a ─ b …          pieza:  x ─ y ─ z ─ t
        a toca y, b toca t
después: … a ─ y ─ z ─ t ─ b …    (x queda como pieza)
```

Por cada hueco, `reach` guarda, por pieza, el índice más bajo y más alto de sus vértices que tocan `Line[gap+1]`;
luego cada vecino de `Line[gap]` en esa pieza da un tramo hasta el más lejano de los dos.

### `Rotate` (`rotate.go`)

La rotación de Pósa, por cualquiera de los dos extremos, pero sin azar:

- Nunca vuelve a un extremo que la línea ya tuvo desde que cambió de largo (`RotatedEnds`). Por eso hay a lo más n
  rotaciones por largo de línea.
- Prefiere un extremo nuevo que pueda extender (toca un vértice libre) o cerrar (la línea está completa y toca al otro
  extremo).

```go
score := 1
if s.HasOffLineNeighbour(newEnd) || (len(s.Line) == s.N && s.HasEdge(newEnd, otherEnd)) {
	score = 2
}
```

## El solver (`solver.go`)

```go
for try := 0; ; try++ {
	for ctx.Err() == nil && !s.CloseIfDone() &&
		(BfsLine(s) || Extend(s) || Take(s) || Rotate(s)) {
	}
	// ...
	if s.Status != NotFound || try >= restarts {
		return s.Outcome(), nil
	}
	s.Restart()
}
```

El `||` corta en el primero que avanza, así que después de cualquier avance se vuelve a probar el más barato. Una
pasada termina cuando ninguno avanza; entonces se reinicia desde otra raíz (`pathcover` v1: 0 reinicios; v2: 100).

## Costo por llamada

| Función | Cota | Veces por intento |
| --- | --- | --- |
| `BfsLine` | O(n²/w + m) | 1 |
| `Extend` | O(n + Δ) | ≤ n (cada una agrega al menos un vértice) |
| `Take` | O(n²/w + m + nΔ) | ≤ n |
| `Rotate` | O(n + Δ(n/w + Δ)) | ≤ n por largo de línea, ≤ n² en total |

`CloseRotations` también vive en este paquete, pero solo lo usa el branching solver: ver [08](08-BranchingSolver.md).

## Qué le falta (y lo toman reductions y windows)

- No usa que un vértice de grado 2 obliga sus dos aristas: arma líneas que ningún ciclo puede tener.
- No puede decir "no hay ciclo".
- Cuando una pieza no encaja en ningún hueco de un solo paso, se queda afuera para siempre.

[^lpd]: La descomposición por caminos largos (*long-path decomposition*) parte un árbol en caminos siguiendo en cada
nodo al hijo de mayor altura; viene del problema del ancestro de nivel (Bender y Farach-Colton, 2004).
