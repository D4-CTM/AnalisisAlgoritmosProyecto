# Ciclo Hamiltoniano

> [!QUESTION]
Dado un grafo no dirigido, ¿existe un ciclo que visite cada nodo exactamente
una vez?

## Definición

- **Ciclo hamiltoniano:** ciclo que pasa por todos los vértices del grafo exactamente una vez y vuelve al vértice inicial.
- **Camino hamiltoniano:** lo mismo, pero sin volver al inicio.
- Un grafo con un ciclo hamiltoniano se llama **hamiltoniano**. Necesita al menos 3 vértices.

Decidir si un grafo es hamiltoniano es un problema **NP-completo**: no se conoce un algoritmo que lo resuelva en tiempo polinomial para todos los grafos. Verificar una respuesta sí es fácil: dado un ciclo, basta revisar en O(n) que cada arista exista y que no se repita ningún vértice.

## Historia breve

| Año | Autor | Aporte |
| --- | --- | --- |
| 1855 | Thomas Kirkman | Estudia qué poliedros tienen un recorrido por todos sus vértices. |
| 1857 | William Rowan Hamilton | Inventa el *Icosian game*: recorrer los 20 vértices de un dodecaedro sin repetir y volver al inicio. El problema toma su nombre. |
| 1952 | Gabriel Dirac | Primera condición suficiente por grados (teorema de Dirac). |
| 1960 | Øystein Ore | Generaliza a Dirac usando pares de vértices no adyacentes. |
| 1962 | Lajos Pósa | Condición suficiente sobre la secuencia de grados. |
| 1962 | Bellman; Held y Karp | Programación dinámica sobre subconjuntos: O(n² · 2ⁿ). |
| 1972 | Richard Karp | Incluye el ciclo hamiltoniano entre sus 21 problemas NP-completos. |
| 1972 | Václav Chvátal | Condición sobre la secuencia de grados ordenada que contiene a Dirac, Ore y Pósa. |
| 1976 | Bondy y Chvátal | Clausura de un grafo: agregar aristas sin cambiar si es hamiltoniano. |
| 1976 | Lajos Pósa | **Rotaciones** de caminos: casi todos los grafos aleatorios suficientemente densos son hamiltonianos. |
| 1987 | Bollobás, Fenner y Frieze | Algoritmo polinomial basado en rotaciones que encuentra el ciclo con alta probabilidad en grafos aleatorios. |
| 2010 | Andreas Björklund | Algoritmo aleatorizado en O(1.657ⁿ), la mejor cota conocida para grafos no dirigidos. |

## Conceptos clave

### Condiciones suficientes (garantizan un ciclo)

Con `n ≥ 3` vértices y `δ` el grado mínimo:

- **Dirac:** si `2·δ ≥ n`, el grafo es hamiltoniano.
- **Ore:** si `grado(u) + grado(v) ≥ n` para todo par de vértices **no adyacentes** `u`, `v`, el grafo es hamiltoniano.
- **Chvátal:** con los grados ordenados `d₁ ≤ d₂ ≤ … ≤ dₙ`, si para todo `i < n/2` se cumple que `dᵢ ≤ i` implica `dₙ₋ᵢ ≥ n − i`, el grafo es hamiltoniano. Contiene a Dirac y a Ore, y se revisa en O(n) una vez ordenados los grados.

Estas condiciones solo prueban que el ciclo existe; no lo construyen. Si no se cumplen, el grafo todavía puede ser hamiltoniano.

### Condiciones necesarias (si fallan, no hay ciclo)

- **Grado ≥ 2:** el ciclo entra y sale de cada vértice, así que un vértice con 0 o 1 aristas lo descarta.
- **Aristas forzadas:** las 2 aristas de un vértice de grado 2 están en cualquier ciclo hamiltoniano. Si un vértice termina con más de 2 aristas forzadas, o las aristas forzadas cierran un ciclo de menos de `n` vértices, no hay ciclo.
- **Conexidad y vértices de corte:** el grafo debe ser conexo, y no puede tener un vértice cuya eliminación lo separe en dos partes. En general, todo grupo de vértices necesita al menos 2 aristas hacia el resto: el ciclo tiene que entrar y salir.

### Cortar el ciclo en la raíz

Todo vértice está en el ciclo, así que se puede fijar cualquiera como **raíz**. Si se corta una de sus dos aristas en el ciclo, este queda como una sola línea: un camino hamiltoniano que empieza en la raíz y termina en un vecino de ella.

```
0 ─ 1 ─ 2 ─ 3 ─ 4 ─ 5
└ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘   (5 es vecino de 0: la línea se cierra)
```

Buscar un ciclo equivale entonces a buscar esa línea.

### Árbol BFS por niveles

Una búsqueda en anchura (BFS) desde la raíz ordena los vértices por **nivel** (distancia a la raíz). En un grafo no dirigido, toda arista une vértices del **mismo nivel** o de **niveles consecutivos**; nunca salta un nivel. Un vértice puede tener varios padres en el nivel anterior.

Sobre el ciclo de 6 vértices, el BFS desde 0 forma dos ramas que se encuentran del otro lado:

```
        0
       / \
      1   5
      |   |
      2   4
       \ /
        3        ← 3 tiene dos padres: 2 y 4
```

### Extensión, inserción y rotación de Pósa

Operaciones sobre un camino `v₁ → v₂ → … → vₖ`:

- **Extensión:** si el extremo `vₖ` tiene un vecino `w` fuera del camino, el camino crece: `v₁ → … → vₖ → w`.
- **Inserción:** si un tramo de vértices fuera del camino `x … y` cumple que `vᵢ` es vecino de `x` y `y` es vecino de `vᵢ₊₁`, el tramo se mete entre ambos: `… vᵢ → x … y → vᵢ₊₁ …`.
- **Rotación de Pósa:** si el extremo `vₖ` es vecino de un vértice interno `vᵢ`, se invierte el tramo que va después de `vᵢ`:

  ```
  v₁ → … → vᵢ → vᵢ₊₁ → … → vₖ     (vₖ es vecino de vᵢ)
  v₁ → … → vᵢ → vₖ → … → vᵢ₊₁     (nuevo extremo: vᵢ₊₁)

  ejemplo:  … 2 → 4 → x → 3   (3 vecino de 4)   →   … 2 → 4 → 3 → x
  ```

  El camino tiene la misma longitud, pero con otro extremo, que quizá sí se pueda extender. Rotar y extender es la base del método de Pósa.

### Por qué el peor caso sigue siendo exponencial

Como el problema es NP-completo, un algoritmo que resolviera **todos** los grafos en tiempo polinomial probaría que P = NP. Por eso todo algoritmo exacto conocido tarda tiempo exponencial en el peor caso.

Lo que sí se puede mejorar es el caso práctico: cuántos grafos se resuelven sin búsqueda (con las condiciones de arriba o con rotaciones), y qué tan pequeño queda el árbol de búsqueda cuando hace falta. Un método polinomial sin retroceso (*backtracking*) puede encontrar ciclos, pero si se atasca solo puede responder "no sé"; para afirmar que **no** hay ciclo necesita una condición necesaria que falle, o revisar todas las alternativas.

## Solvers del proyecto

| Solver | Paquete (`backend/lib/solvers/hamiltonian/`) | Idea | Peor caso |
| --- | --- | --- | --- |
| Fuerza bruta v1 | `bruteForce` | *Backtracking* sobre la interfaz `Graph`, creciendo el camino por ambos extremos de forma alternada. | O(n!) |
| Fuerza bruta v2 (por defecto) | `bruteForce` | El mismo *backtracking*, convirtiendo el grafo a bitmap: busca vecinos no visitados de 64 en 64 con operaciones de bits. | O(n!) |
| Held–Karp v1 | `heldKarp` | Programación dinámica sobre subconjuntos de vértices, desde el vértice 0. Acepta hasta 28 vértices. | O(2ⁿ · n) |
| Branching solver v1 | `branchingSolver` | Reducciones por aristas forzadas, una línea inicial sacada de un árbol BFS que crece con extensiones, inserciones y rotaciones de Pósa, búsquedas exactas en ventanas de hasta 20 vértices, una búsqueda completa sobre las rotaciones de Pósa de la línea cuando ya pasa por todos los vértices, y reinicios desde otras raíces. Responde "no se encontró", no "no existe", salvo cuando las aristas forzadas prueban que no hay ciclo. | Polinomial, pero puede no encontrar el ciclo |
| Pósa, reductions, pathCover, windows | `posa`, `reductions`, `pathCover`, `windows` | Cada técnica del branching solver como solver propio, más el algoritmo aleatorio de Pósa como línea base, para medir qué aporta cada una. | Polinomial, pero pueden no encontrar el ciclo |

- Fuerza bruta se usa por HTTP en `PUT /api/graph/:graphType/hamiltonian[/:version]`. Todos se comparan con la herramienta de benchmarks (`-solvers held,brute,branching,...`).
- Todos menos Held–Karp se detienen con un error si algún vértice tiene 1 arista o menos.

Cada solver, función por función y en orden de lectura hasta el branching solver: [Solvers/](HamiltonianCycleAproaches/Solvers/README.md).

Branching solver: el diseño en [BranchingSolver.md](HamiltonianCycleAproaches/BranchingSolver/BranchingSolver.md), las técnicas en [BranchingSolverTechniques.md](HamiltonianCycleAproaches/BranchingSolver/BranchingSolverTechniques.md), y cómo se llegó a él (incluidos branch & prune y branch shift, los solvers anteriores) en el [registro de cambios](HamiltonianCycleAproaches/changeLog.md).
