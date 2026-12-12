# 1. El estado compartido (`pathCover/core`)

Todas las aproximaciones trabajan sobre el mismo `State`: una **línea** (el camino que queremos cerrar en ciclo) y
**piezas** (caminos fuera de la línea). Cada vértice está en la línea o en exactamente una pieza. Ninguna etapa tiene
que reparar nada después de mover vértices: solo mueve tramos entre piezas y línea.

## `Bitset` (`bitset.go`)

Un conjunto de vértices, un bit por vértice, guardado en palabras de 64 bits.

```go
type Bitset []uint64

func (b Bitset) Has(v uint32) bool {
	return b[v/64]&(1<<(v%64)) != 0
}
```

| Operación | Costo |
| --- | --- |
| `Has`, `Add`, `Remove` | O(1) |
| `Count` (popcount palabra por palabra) | O(n/w) |
| `All` (recorre los bits encendidos) | O(n/w + k), k = elementos |

`All` salta las palabras vacías y saca cada bit con `TrailingZeros64`, así que recorrer los vecinos de v cuesta
O(n/w + deg(v)).

## `State` (`state.go`)

```go
type State struct {
	N       int
	Adj     []Bitset   // aristas que todavía se pueden usar
	Forced  []Bitset   // aristas que todo ciclo usa (subconjunto de Adj)
	Line    []uint32   // el camino que se está armando
	Pos     []int32    // índice de cada vértice en la línea, o en su pieza
	Pieces  [][]uint32 // los caminos fuera de la línea
	PieceOf []int32    // pieza de cada vértice, o NoIndex si está en la línea
	Root    uint32
	Status  Status
	// ...
}
```

(Extracto: el struct completo también tiene `Cycle`, `Rand`, `RotatedEnds`, `FailedWindows` y `Stats`.)

- **`Pos` + `PieceOf`:** `PieceOf[v] == NoIndex` dice que v está en la línea y `Pos[v]` es su índice ahí; si no,
  `Pos[v]` es su índice dentro de `Pieces[PieceOf[v]]`. Las dos preguntas ("¿dónde está v?") son O(1).
- **Línea completa** ⇔ `len(Pieces) == 0`.
- **`Rand`:** un PCG con semilla; es la única fuente de azar, así que la semilla fija toda la corrida.

### Construcción

```go
func NewState(g graph.Graph, seed uint64) (*State, error) {
	// ...
	for v := range uint32(n) {
		s.Adj[v] = NewBitset(n)
		s.Forced[v] = NewBitset(n)
		neighbours, _, err := g.UnweightedNeighboors(v, -1)
		// ...
		for u := range neighbours {
			s.Adj[v].Add(u)
		}
	}
	s.Start()
	return s, nil
}
```

`NewState` es el único punto que depende de cómo llega el grafo, porque lo copia a los bitsets:

| Representación | Costo de `NewState` |
| --- | --- |
| Lista | Θ(n²/w + m): reservar los bitsets + marcar cada arista |
| Bitmap | Θ(n²/w + m) |
| Matriz | Θ(n²): leer cada celda |

De ahí en adelante todo trabaja sobre bitsets y su costo ya no depende de la representación.

- **`Start`:** cada vértice es su propia pieza y la raíz es el de mayor grado (el de menor etiqueta en empate). Llama
  `Degree` dos veces por vértice: Θ(n²/w).
- **`Reindex`:** rehace `Pos` y `PieceOf` desde `Line` y `Pieces`. Solo toca vértices (línea + piezas = n): O(n).
- **`Restart`:** tira la línea y las piezas, vuelve a `Start` y sortea una raíz nueva con `Rand`. Las aristas quitadas
  y las ventanas fallidas se conservan. O(n²/w).
- **`CheckDegrees`:** error si un vértice tiene menos de 2 aristas (el corte temprano que comparten todos los solvers).
- **`CloseIfDone`:** si la línea tiene los n vértices y sus extremos se tocan, marca `Found` y copia el ciclo.

### El contexto

```go
func (s *State) Tick() bool {
	s.steps++
	if s.steps&CtxCheckMask == 0 && s.ctx != nil && s.ctx.Err() != nil {
		s.stopped = true
	}
	return !s.stopped
}
```

Los ciclos largos dentro de una etapa llaman `Tick`; cada 2¹⁶ pasos revisa el contexto (timeout del CLI o cliente
HTTP que se desconecta).

## Mover vértices (`line.go`)

| Función | Qué hace | Costo |
| --- | --- | --- |
| `AppendLine(vs)` | pone vs al final de la línea | O(\|vs\|) |
| `InsertLine(at, vs)` | inserta vs antes de `at` y corrige `Pos` de lo que se movió | O(n) |
| `ReverseLine(i, j)` | invierte `Line[i..j]` (la rotación de Pósa) | O(j − i) |
| `CutStretch(p, from, to)` | saca un tramo de la pieza p; lo que sobra a cada lado queda como pieza | O(\|pieza\|) |
| `RemovePiece(p)` | mueve la última pieza al hueco de p, así ningún otro índice cambia | O(\|última\|) |
| `SpliceLine(lo, hi, path)` | reemplaza `Line[lo..hi]` por `path`, que trae vértices de la línea y piezas enteras | O(n) |
| `HasOffLineNeighbour(v)` | ¿v toca algún vértice fuera de la línea? | O(n/w + deg v) |

```go
func (s *State) CutStretch(p int32, from, to int) []uint32 {
	piece := s.Pieces[p]
	lo, hi := min(from, to), max(from, to)

	taken := slices.Clone(piece[lo : hi+1])
	if from > to {
		slices.Reverse(taken)
	}
	// ...
	left, right := slices.Clone(piece[:lo]), slices.Clone(piece[hi+1:])
	// left se queda en el lugar de p; right pasa a ser una pieza nueva
}
```

## La respuesta (`result.go`)

```go
const (
	NotFound Status = iota // se rindió: puede haber ciclo o no
	Found                  // Outcome.Cycle tiene el ciclo
	ProvenNone             // una reducción probó que no hay ciclo
)
```

`WithOutcome` y `WithRestarts` adaptan un solver que devuelve `Outcome` al `SolverFunc` común: el `bool` es `true`
solo con `Found`, y si se pasa un `*Outcome` recibe la respuesta de tres valores y el ciclo.
