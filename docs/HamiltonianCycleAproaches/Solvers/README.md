# Solvers del ciclo hamiltoniano, en orden de lectura

Cada archivo explica un solver: qué estructuras usa, qué hace cada función y cuánto cuesta una llamada. Están en el
orden en que conviene leerlos: cada uno usa lo de los anteriores, y el último, el `branchingSolver`, los junta a todos.

| # | Archivo | Código (`backend/lib/solvers/hamiltonian/`) | Tipo |
| --- | --- | --- | --- |
| 1 | [El estado compartido](01-State.md) | `pathCover/core/state.go`, `bitset.go`, `line.go`, `result.go` | Estructura |
| 2 | [Fuerza bruta](02-BruteForce.md) | `bruteForce/v2.go` | Exacto |
| 3 | [Held–Karp](03-HeldKarp.md) | `heldKarp/v1.go` | Exacto |
| 4 | [Pósa](04-Posa.md) | `posa/core/posa.go` | Aproximación (línea base) |
| 5 | [Path cover](05-PathCover.md) | `pathCover/core/` + `structures/bfs/` | Aproximación |
| 6 | [Reductions](06-Reductions.md) | `reductions/core/` | Aproximación (prueba el "no") |
| 7 | [Windows](07-Windows.md) | `windows/core/` | Aproximación (búsqueda exacta local) |
| 8 | [Branching solver](08-BranchingSolver.md) | `branchingSolver/` | Aproximación final |

## Quién usa a quién

```
bruteForce/v2 ── graph.ToBitMap            heldKarp/v1 ── graph.ToBitMap

pathCover/core (State, Bitset, línea, piezas, Outcome)
 ├── posa/core          Extend y Rotate aleatorios sobre el State
 ├── pathCover/core     BfsLine, Extend, Take, Rotate, CloseRotations (+ structures/bfs)
 ├── reductions/core    Propagate
 ├── windows/core       Window, CloseWindow (backtracking ≤ 12, Held–Karp ≤ 20)
 └── branchingSolver    Propagate → BfsLine → Extend, Take, CloseWindow, Rotate, CloseRotations, Window → Restart
```

Los dos exactos no usan el `State`: trabajan directo sobre el bitmap del grafo. Todos los demás comparten el mismo
`State`, así que una técnica se puede correr sola (su propio solver, para medirla) o dentro del `branchingSolver`.

## Notación

- n: vértices; m: aristas; Δ: grado máximo; w = 64, los bits de una palabra.
- Las cotas que se dan son por llamada; cómo se suman está en [08-BranchingSolver.md](08-BranchingSolver.md).
- El diseño y las decisiones del branching solver están en [BranchingSolver.md](../BranchingSolver/BranchingSolver.md),
  y lo que se quitó, en el [registro de cambios](../changeLog.md).
