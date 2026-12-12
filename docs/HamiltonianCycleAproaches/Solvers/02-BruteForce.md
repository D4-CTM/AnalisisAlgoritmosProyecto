# 2. Fuerza bruta (`bruteForce/v2.go`)

Exacto. Prueba todos los caminos simples desde el vértice 0 y responde sí en cuanto uno pasa por todos y sus extremos
se tocan. Es la verdad de referencia de los tests y del benchmark.

## Estructura

```go
type bitSolver struct {
	rows    []uint64 // la fila del vértice i es rows[i*words : (i+1)*words]
	visited []uint64 // bit j encendido si j ya está en el camino
	words   uint32   // palabras de 64 bits por fila
	verts   uint32
	ctx     context.Context
	steps   uint32 // llamadas a solve; el ctx se revisa cada 2^16
}
```

El grafo se convierte primero con `graph.ToBitMap` (no hace nada si ya es bitmap). Así, los vecinos no visitados de
un vértice salen de 64 en 64 con un `&^`.

## Flujo

1. `SolverV2`: rechaza n < 3, convierte, y corre `checkDegrees` (error si algún vértice tiene grado ≤ 1).
2. `solve(head, tail, count)`: crece el camino por `head` y en la siguiente llamada por el otro extremo, porque
   intercambia los papeles al recurrir.

```go
func (s *bitSolver) solve(head, tail, count uint32) (bool, error) {
	if count == s.verts {
		return s.rows[head*s.words+tail/64]>>(tail%64)&1 == 1, nil
	}
	// ... ctx cada 2^16 llamadas
	for w, word := range s.row(head) {
		candidates := word &^ s.visited[w]
		for candidates != 0 {
			b := uint32(bits.TrailingZeros64(candidates))
			bit := uint64(1) << b

			s.visited[w] |= bit
			if ok, err := s.solve(tail, uint32(w)*64+b, count+1); err != nil || ok {
				return ok, err
			}
			s.visited[w] &^= bit

			candidates &= candidates - 1
		}
	}
	return false, nil
}
```

- **Alternar extremos** (`solve(tail, …)`): el camino crece por las dos puntas. Si un extremo queda encerrado, la rama
  muere antes que creciendo siempre por el mismo lado.
- **Deshacer** sigue a la pila de llamadas: se marca el bit, se recurre y se desmarca.

## Costo

| Caso | Cota | Por qué |
| --- | --- | --- |
| Peor | O((n−1)! · n/w) | hasta (n−1)! caminos desde el vértice 0, y cada paso recorre n/w palabras de la fila |
| Mejor | Θ(n²/w) | `checkDegrees` siempre cuenta los bits de las n filas; si el primer camino cierra, la búsqueda es O(n · n/w) |
| Memoria | Θ(n²/w) | el bitmap; la pila de recursión es O(n) |

En grafos ralos solo se ramifica entre vecinos, así que en la práctica es mucho menos que (n−1)!: con grado d el árbol
tiene a lo más (d−1)ⁿ hojas.
