# Branch & Prune Solver

Solver exacto de ciclo hamiltoniano que combina condiciones por grados, un árbol BFS por niveles, la unión de ramas de ese árbol y rotaciones de Pósa. Los conceptos base (Dirac, Chvátal, rotaciones) están en [HamiltonianCycle.md](HamiltonianCycle.md).

> [!NOTE]
> Hay dos versiones:
> - **`RawSolver`: la oficial para benchmarks.** Solo el algoritmo central: BFS desde el vértice 0, división en caminos y unión. Responde con un ciclo o "desconocido". Es la que se compara contra fuerza bruta y, más adelante, contra Held–Karp (sección [Solver para benchmarks](#solver-para-benchmarks-rawsolver)).
> - **`Solve`: el solver completo.** Agrega lo que se sabe que ayuda (orden por grado, validaciones, pruebas estructurales y una búsqueda exacta) para responder siempre. Es lo que usa el endpoint (sección [Primer borrador](#primer-borrador)).
>
> Las validaciones son opcionales, para robustez; no son el objetivo del algoritmo.

## Estado

| Parte | Archivo | Estado |
| --- | --- | --- |
| Orden de vértices por grado | `backend/lib/HamiltonianSolver/branchPrune/branchPrune.go` | Implementado |
| Validador por grados | `backend/lib/HamiltonianSolver/branchPrune/validator.go` | Implementado |
| Árbol BFS con todos los padres y subárboles | `backend/lib/bfs/bfs.go` | Implementado |
| Endpoints Mermaid / DOT del árbol BFS | `backend/routes/bfs.go` | Implementado |
| Pruebas estructurales (conexidad, bipartito, vértice de corte) | `branchPrune/structure.go` | Borrador |
| División del árbol en caminos | `branchPrune/pieces.go` | Borrador |
| Unión de piezas y rotaciones de Pósa | `branchPrune/merge.go` | Borrador |
| Búsqueda exacta con poda | `branchPrune/search.go` | Borrador |
| `Solve`, `BranchPruneSolver` y endpoint `PUT .../hamiltonian/branch-prune` | `branchPrune/branchPrune.go`, `backend/routes/branchPrune.go` | Borrador |
| `RawSolver`: el algoritmo central, para benchmarks | `branchPrune/raw.go` | Oficial para benchmarks |
| Herramienta de benchmarks (`branch-prune-raw`, `branch-prune`, `brute-v1`, `brute-v2`) | `backend/cmd/bench` | Implementado |

## Flujo

```
createVertexTopples + countingSort   vértices ordenados por grado
        │
validate                              HAMILTONIAN / NOT_HAMILTONIAN / UNKNOWN / error
        │ UNKNOWN
bfs.BFS (raíz = vértice de menor grado)
        │
structure                             conexo, bipartito con lados iguales, sin vértice de corte
        │ UNKNOWN
splitPaths → merger.run               uniones + rotaciones de Pósa → ciclo, o "atascado" (no prueba nada)
        │ atascado
searcher.run                          búsqueda exacta con poda → ciclo o NOT_HAMILTONIAN
```

## Implementado

### Orden por grado

`createVertexTopples` arma un `_VertexTopple{idx, edges}` por vértice con `NeighbootCount` y los ordena de menor a mayor grado con `countingSort`.

- Todo grado es menor que `n`, así que cada grado tiene su propio casillero: el orden cuesta **O(n)** en todos los casos y es estable.
- Antes se usaba un quicksort con partición de Lomuto. Con muchos grados repetidos (lo normal: los grados se concentran en un rango pequeño) degeneraba a O(n²) con recursión de profundidad `n`. Medido con todos los vértices de grado 2: **241 ms** con quicksort contra **0.5 ms** con counting sort, para `n = 40 000`.

El costo de contar los grados depende de la estructura: O(n) en lista, O(n²/64) en bitmap y O(n²) en matriz.

### Validador

`validate(g, topples)` devuelve un `verdict`:

| Valor | Significado |
| --- | --- |
| `UNKNOWN` | Ninguna regla decide: hace falta la búsqueda. |
| `HAMILTONIAN` | Existe un ciclo hamiltoniano. |
| `NOT_HAMILTONIAN` | No puede existir un ciclo hamiltoniano. |

Las reglas se aplican en orden:

1. **Grado mínimo ≤ 1:** devuelve un error, la misma parada temprana que usan los solvers de fuerza bruta.
2. **Dirac (`dirac`):** `2·δ ≥ n` → `HAMILTONIAN`. Se escribe así para no redondear `n/2` hacia abajo con `n` impar.
3. **Chvátal (`chvatal`):** una pasada O(n) sobre la secuencia ordenada (con índices desde 0: si `d[i-1] ≤ i` entonces `d[n-i-1] ≥ n-i`, para `1 ≤ i < n/2`) → `HAMILTONIAN`.
4. **Aristas forzadas (`forcedEdges`):** las 2 aristas de cada vértice de grado 2 están en todo ciclo. Un *union-find* une los vértices conectados por aristas forzadas:
   - un vértice con más de 2 aristas forzadas → `NOT_HAMILTONIAN`;
   - una arista forzada cierra un ciclo de menos de `n` vértices → `NOT_HAMILTONIAN`;
   - una arista forzada cierra un ciclo de exactamente `n` vértices → `HAMILTONIAN` (ese ciclo es la respuesta).

   Los vértices de grado 2 están al inicio del arreglo ordenado, así que el recorrido se detiene en el primero de grado mayor. Una arista entre dos vértices de grado 2 se cuenta una sola vez.

**Costo de `forcedEdges`:** parece O(n³) por sus tres ciclos anidados, pero no lo es:

- el ciclo externo recorre hasta `n` vértices;
- el ciclo de vecinos da exactamente 2 vueltas (solo corre para vértices de grado 2); su costo real es listar los vecinos: O(1) en lista, O(n/64) en bitmap, O(n) en matriz;
- `find` hace a lo más log n pasos gracias a la unión por tamaño, y con compresión de caminos el costo amortizado es α(n) (≤ 4 en la práctica).

Total: **O(n)** en lista, **O(n²/64)** en bitmap y **O(n²)** en matriz.

**Pruebas:** en 20 000 grafos aleatorios (4 a 10 vértices, lista y bitmap) el validador coincidió con `SolverV2` cada vez que decidió, y ambos devolvieron los mismos errores de parada temprana.

**Peor caso medido** (un ciclo simple, todos los vértices de grado 2: pasa por todas las reglas y `forcedEdges` recorre todo):

| Estructura | n | Orden | Validador completo |
| --- | --- | --- | --- |
| Lista | 10 000 | 0.1 ms | 3.1 ms |
| Lista | 80 000 | 1.4 ms | 30.0 ms |
| Bitmap | 10 000 | 1.9 ms | 4.7 ms |
| Bitmap | 40 000 | 21.5 ms | 56.4 ms |
| Matriz | 2 000 | 2.9 ms | 8.6 ms |
| Matriz | 8 000 | 77.6 ms | 160.6 ms |

La lista crece linealmente; el bitmap y la matriz crecen como n², que es el costo de leer el grafo en esas estructuras.

### Árbol BFS (`backend/lib/bfs`)

`BFS(g, root)` devuelve un `*BFSTree` que guarda **todos** los padres de cada vértice, no solo el primero encontrado. Estrictamente es un DAG.

| Campo | Contenido |
| --- | --- |
| `Root` | Vértice de inicio. |
| `Level[v]` | Distancia desde `Root`, o `UNREACHED` si `v` está en otra componente. |
| `Parents[v]` | Todos los vecinos de `v` un nivel más cerca de la raíz, en el orden en que se sacaron de la cola. |
| `Children[v]` | Todos los vecinos de `v` un nivel más lejos: el inverso de `Parents`. |
| `Order` | Vértices en orden de BFS, ordenados por nivel. |

- Las aristas entre vértices del **mismo nivel** no se guardan (no son de padre a hijo). El diseño de la unión de ramas las necesita, así que habrá que agregarlas.
- `Connected()` indica si se alcanzaron todos los vértices.
- `Subtree(v)` devuelve la parte del árbol que cuelga de `v`: `v` y todo lo alcanzable por `Children`. Los ids no cambian, `Level` queda relativo a `v` y `Parents` solo lista padres dentro del subárbol. Como un vértice puede tener varios padres, **los subárboles se pueden traslapar**: un descendiente compartido aparece en el subárbol de cada padre.
- Costo: O(n + m) en lista, O(n²/64 + m) en bitmap, O(n²) en matriz. `Subtree` cuesta el tamaño del subárbol más sus aristas.

**Pruebas:** en 3 000 grafos aleatorios (las tres estructuras) los niveles son distancias reales, `Parents[v]` es exactamente el conjunto de vecinos del nivel anterior y `Order` está ordenado por nivel. En 1 000 grafos `Children` es el inverso exacto de `Parents` y `Subtree(v)` coincide, para cada `v`, con un recorrido directo por `Children`.

#### Endpoints

```
PUT /api/graph/:graphType/bfs/mermaid?root=0&subtree=1   → {"mermaid", "root", "connected"}
PUT /api/graph/:graphType/bfs/dot?root=0&subtree=1       → descarga bfs.dot
```

- El cuerpo es el campo `data` de un grafo, igual que en `/mermaid` y `/dot`. Acepta `?useBitmap=true`.
- `root` (por defecto 0): vértice donde empieza el BFS.
- `subtree` (opcional): construye el árbol desde `root` y devuelve solo la rama que cuelga del vértice indicado. No es lo mismo que `?root=` con ese vértice, que haría un BFS nuevo desde ahí.
- En el dibujo, la arista al primer padre es sólida y las de los padres extra son punteadas, así que las aristas sólidas forman un árbol normal. La raíz va en negrita, no hay pesos y los vértices no alcanzados se omiten (`connected: false` lo indica).
- En grafos de lista, Go recorre los mapas en orden aleatorio, así que el primer padre puede cambiar entre llamadas; los niveles y el conjunto de padres no.

## Solver para benchmarks: `RawSolver`

```go
res, err := hamiltonian.RawSolver(g) // RawResult{Hamiltonian, Cycle, Joins, Rotations, Duration}
```

El algoritmo central sin nada agregado:

```
bfs.BFS (raíz = vértice 0) → splitPaths → merger.run → ciclo, o "desconocido"
```

- **Qué deja fuera:** el orden por grado y la raíz de menor grado (son optimizaciones propias), `validate`, las pruebas estructurales y la búsqueda exacta. Las validaciones están probadas que ayudan, pero no son parte del algoritmo, y con ellas la comparación mediría reglas conocidas en lugar de la idea.
- **Respuestas:** `Hamiltonian = true` con el ciclo, que empieza en el vértice 0 y se verifica arista por arista, o `false`, que significa **desconocido**: la unión se atascó, y eso no prueba nada. Un vértice con una sola arista no es un error aquí; simplemente no se puede cerrar un ciclo.
- **Tiempo:** BFS, listas de adyacencia, división en caminos y unión. No incluye la conversión a bitmap ni la verificación final del ciclo.
- **En la herramienta de benchmarks** se llama `branch-prune-raw`. Sus respuestas "desconocido" salen como `unknown` en la columna `branchPruneRaw_verdict` y nunca cuentan como desacuerdo ni como la más rápida.

```bash
cd backend
go run ./cmd/bench gen
go run ./cmd/bench run -solvers brute-v2,branch-prune-raw -timeout 1s
```

### Resultados

Medido con `cmd/bench` sobre 440 grafos guardados (n = 8 a 30, grado promedio 3, 4, 6 y 12, la mitad hamiltonianos y la mitad aleatorios), con `brute-v2` como referencia, y analizado con duckdb sobre `bench-data/results.csv`.

**Qué tan seguido construye el ciclo:**

| El grafo… | Grafos | `RawSolver` construyó el ciclo |
| --- | --- | --- |
| tiene un ciclo | 348 | 316 (90.8 %) |
| tiene un vértice con una sola arista | 85 | 0 (no puede tener ciclo) |
| no tiene ciclo | 6 | 0 |
| fuerza bruta pasó de 1 s | 1 | 1 |

Nunca afirmó un ciclo que no existe. En la prueba unitaria, sobre 5 000 grafos de 5 a 16 vértices, construyó el ciclo en 4 458 de los 4 513 hamiltonianos (98.8 %).

**Velocidad en los grafos donde ambos respondieron** (razón = tiempo de `brute-v2` ÷ tiempo de `RawSolver`; mayor que 1 significa que `RawSolver` es más rápido):

| Grado promedio | n | Razón mediana | `RawSolver` más rápido en | Razón de tiempos totales |
| --- | --- | --- | --- | --- |
| 3–4 | 20–30 | 6.6× | 73 % | 169× |
| 6 | 20–30 | 1.2× | 54 % | 373× |
| 12 | 20–30 | 0.02× | 7 % | 5× |
| 3–4 | 8–16 | 0.06× | 5 % | 0.5× |
| 6 | 8–16 | 0.03× | 8 % | 2.6× |
| 12 | 8–16 | 0.01× | 0 % | 0.0× |

**Lo que muestran:**

- **Grafos dispersos y grandes:** ahí gana el algoritmo, unas 6.6 veces en el grafo típico.
- **Grafos chicos o densos:** fuerza bruta gana el grafo típico por 15 a 100 veces. `RawSolver` paga un costo fijo de 10 a 40 µs (BFS, listas de adyacencia y división en caminos), mientras que en esos grafos el primer camino de fuerza bruta casi siempre funciona en cientos de nanosegundos.
- **Totales:** favorecen a `RawSolver` en casi todos los grupos, pero eso viene de unos pocos grafos donde fuerza bruta tarda muchísimo (hasta 273 ms, o más de 1 s), no del grafo típico. El resultado defendible es "peor caso mucho menor", no "siempre más rápido".
- **Dónde se va el tiempo** (medido en `Solve`, que usa las mismas piezas): con grado promedio 12 y n = 25, la preparación (BFS + listas de adyacencia) toma unos 18 µs y la unión unos 11 µs. La BFS recorre el grafo por la interfaz `Graph` y las listas se construyen aparte desde el bitmap; construir primero las listas y hacer la BFS sobre ellas reduciría ese costo fijo.

**Límites del conjunto de datos:** solo 6 de los 440 grafos no tienen ciclo. Con estas cantidades de aristas, el generador aleatorio casi siempre produce un grafo hamiltoniano, o deja un vértice con una sola arista. Todavía se sabe poco de cómo se comporta el algoritmo cuando no hay nada que encontrar.

**Consultas usadas** (desde `backend/`):

```sql
-- duckdb: qué responde RawSolver según la respuesta de brute-v2
-- (formato actual del CSV: una fila por grafo, un tiempo y un veredicto por solver)
SELECT bruteForceV2_verdict AS verdad, count(*) AS grafos,
       count(*) FILTER (WHERE branchPruneRaw_verdict = 'hamiltonian') AS construyo_ciclo
FROM 'bench-data/results.csv'
GROUP BY ALL;
```

## Primer borrador

`Solve(g)` devuelve un `Result` con la respuesta, la etapa que decidió (`DecidedBy`: `validate`, `structure`, `merge` o `search`), el ciclo si se construyó, la raíz, el trabajo de la unión (`Joins`, `Rotations`) y de la búsqueda (`SearchNodes`), y la duración. `BranchPruneSolver(g)` tiene la misma firma que los solvers de fuerza bruta. Todo se hace sobre el bitmap del grafo (la conversión no entra en la duración).

### Etapas

1. **`validate`:** sin cambios.
2. **`structure`:** BFS desde el vértice de menor grado. `NOT_HAMILTONIAN` si el grafo no es conexo, si es bipartito con lados de distinto tamaño (lados = niveles pares e impares; es bipartito cuando no hay aristas del mismo nivel) o si tiene un vértice de corte (Tarjan, con pila explícita). O(n + m).
3. **Unión (`merge.go`):** `splitPaths` divide el árbol de primeros padres en caminos disjuntos; en cada vértice sigue el hijo más alto y los demás empiezan caminos nuevos. La línea empieza con el camino de la raíz. Movimientos, reintentados después de cada cambio:
   - **Extender:** el final de la línea es vecino de un vértice `x` de una pieza; se agrega el tramo de `x` a un extremo de la pieza (el más largo). Es el caso 1, en cualquier dirección.
   - **Insertar:** un vértice `a` de la línea es vecino de `x`, y caminando la pieza desde `x` se llega a un `y` vecino del siguiente o anterior de `a`; el tramo `x … y` entra entre ambos. Son los casos 2 y 3. Lo que sobra de la pieza a cada lado queda como pieza propia: así vuelven a entrar los huérfanos.
   - **Rotar:** busca hasta 6 rotaciones de Pósa por adelantado un final útil (con un vecino fuera de la línea, o vecino de la raíz para cerrar), deshaciendo las que no sirven; si no hay, hace una rotación simple hacia un final no usado.

   Termina porque las piezas solo entran a la línea y cada rotación simple gasta un final nuevo por longitud. Si se atasca, no prueba nada.
4. **Búsqueda (`search.go`):** crece un camino desde la raíz y retrocede; es completa, así que su `false` sí es una prueba. Poda: aristas libres (todo vértice fuera del camino necesita 2 vecinos disponibles), siguiente forzado (un vecino de la cabeza con exactamente 2 disponibles), arista de cierre (la raíz necesita un vecino libre), y división (los vértices restantes deben ser alcanzables desde la cabeza). Prueba primero los candidatos con menos aristas libres.

Todo ciclo que devuelven la unión o la búsqueda se verifica arista por arista antes de responder.

### Resultados

- **Contra `SolverV2`:** coincide en 20 000 grafos aleatorios (5 a 14 vértices, lista, bitmap y matriz) y en 2 000 grafos dispersos (12 a 24 vértices, grado promedio 3 a 5), incluidos los no hamiltonianos. Las 9 figuras de prueba (ciclo de 6, K4, el grafo de 7 vértices, la escalera 2×3, `r/a/v/c`, dos triángulos, dos cuadrados con un vértice común, K2,3 y Petersen) dan la respuesta correcta en cada etapa y desde cada raíz.
- **La unión sola** resolvió unos 6 200 de los 7 000 grafos que llegaron a ella en la prueba general.
- **Grafos hamiltonianos grandes, solo la unión:**

| Grado promedio | n = 1 000 | n = 4 000 | n = 10 000 |
| --- | --- | --- | --- |
| 6 | 5/5, 11 ms | 3/5, 130 ms | 0/5, 0.4 s |
| 20 | 5/5, 8 ms | 5/5, 85 ms | 5/5, 0.4 s |

- **Profundidad de las rotaciones** (grafos hamiltonianos, grado promedio 6, cuántos de 40 resuelve la unión): con 1 rotación, 19 de 40 en n = 200 y 0 de 40 en n = 1 000; con 6, 38 de 40 y 35 de 40.
- **Contra fuerza bruta en grafos dispersos de 20 a 49 vértices:** 33 grafos en 6 ms en total. `SolverV2` necesitó 1.9 s para 30 de ellos y pasó de 2 s en los otros 3, que este solver resolvió en 70 µs a 4.5 ms.
- **Punto débil:** grafos con grado promedio cerca de 3. La unión casi nunca termina ahí, y la búsqueda crece de forma exponencial: con n = 200 tomó entre 230 000 y 23 millones de nodos (hasta 0.8 s), y con n = 500 no terminó en 2 minutos.

### Endpoint

```
PUT /api/graph/:graphType/hamiltonian/branch-prune[?withCycle=true]
→ {"isHamiltonian", "decidedBy", "root", "joins", "rotations", "searchNodes", "duration", ["cycle"]}
```

Mismo cuerpo que el de fuerza bruta; los errores (por ejemplo, un vértice con una sola arista) devuelven `400`.

## Diseño del algoritmo

### Base: el ciclo como una línea

Si se corta una de las aristas de la raíz en el ciclo, este queda como una línea que empieza en la raíz y termina en uno de sus vecinos, es decir, en el **nivel 1** del BFS. En el árbol BFS, el ciclo aparece como dos ramas que bajan desde la raíz y se encuentran del otro lado; la línea baja por una rama y sube por la otra.

```
        0                       0 ─ 1 ─ 2 ─ 3 ─ 4 ─ 5
       / \                      └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘
      1   5          →
      |   |                     baja: 0 → 1 → 2 → 3
      2   4                     sube: 3 → 4 → 5, y 5 es vecino de 0
       \ /
        3
```

Elegir como raíz el vértice de menor grado reduce las opciones: con grado 2, los dos extremos de la línea quedan fijos.

### Unión de dos ramas

Se toma una rama A como línea principal y otra rama B como fuente de piezas. Las aristas que no son del árbol (padres extra y aristas del mismo nivel) se llaman **aristas de adyacencia**.

1. Recorrer A por niveles. En cada vértice `cur`, buscar aristas de adyacencia hacia B en el **mismo nivel o el superior**. Como en BFS ninguna arista salta niveles, solo hay que revisar los niveles `L` y `L − 1`.
2. Al encontrar una, guardar `({before, cur, after}, nivel de cur)` y subir por B desde el vértice destino `x`.
3. Según lo que se encuentre al subir:

| Caso | Al subir por B se encuentra… | Resultado |
| --- | --- | --- |
| 1 | La raíz, y `after == nil` (`cur` es el final de la línea) | Se agrega el tramo de B al final: `cur → x → … → tope de B`, y el tope de B es vecino de la raíz. |
| 2 | Un vértice `y` vecino de `after` | Se inserta el tramo `x … y` entre `cur` y `after`. |
| 3 | Un vértice `y` vecino de `before` | Se inserta el tramo `y … x` entre `before` y `cur`, y se vuelve a bajar desde el nivel de `before`. |
| 4 | Nada | Se deja un **pin** en ese nivel; si luego otro vértice apunta a B, se retoma. |

Los casos 1 a 3 son el mismo movimiento: **insertar un tramo de B en A**, a un lado u otro de `cur`. El caso 1 es el caso 2 usando como `after` la arista de cierre hacia la raíz.

| Caso | Tramo de B | Dónde se inserta | Aristas necesarias |
| --- | --- | --- | --- |
| 1 | `x … tope de B` | después de `cur` (final de la línea) | `cur ┄ x`; tope de B ┄ raíz (siempre se cumple: está en el nivel 1) |
| 2 | `x … y` | entre `cur` y `after` | `cur ┄ x`, `y ┄ after` |
| 3 | `x … y` | entre `before` y `cur` | `before ┄ y`, `x ┄ cur` |

**Reglas adicionales:**

- **Reescaneo:** después de cada inserción se vuelven a revisar los niveles insertados, porque los vértices nuevos pueden tener sus propias aristas hacia B u otras ramas.
- **Vértices huérfanos:** al tomar un tramo de B, los vértices que colgaban debajo de él quedan sin lugar. El extremo de la línea puede bajar por una arista del árbol hacia su hijo y seguir desde ahí (ver el ejemplo `r/a/v/c`).
- **Ambas direcciones:** una coincidencia puede ir del extremo de la línea hacia un nivel inferior, que la regla "mismo nivel o superior" no ve desde A. Se resuelve revisando también desde B, o permitiendo que el extremo mire un nivel abajo.
- **Dar en lugar de tomar:** la misma lógica vista desde A: buscar dónde mover vértices de A a otra rama. No encuentra más ciclos que tomar, pero decide qué rama queda como línea principal.

### Reemplazos internos (rotaciones de Pósa)

Cuando ya no quedan piezas por unir, se reacomoda el interior de la línea para cambiar su extremo. Por ejemplo, tras el caso 3 la línea queda `… 2 → 4 → 3`, y ni 5 ni 6 pueden cerrarla. Como 3 tiene de padres a `[2, 4]`, se puede intercambiar: `… 2 → 3 → 4`. Ahora el extremo es 4, que es vecino de 5, y 5 trae a 6.

Ese intercambio es una **rotación de Pósa** con un tramo de 2 vértices. El caso general reordena un tramo más largo:

```
… 2 → 4 → x → 3   (3 vecino de 4)   →   … 2 → 4 → 3 → x
```

Solo vale la pena cuando el nuevo extremo puede seguir extendiendo la línea.

### Varias ramas y ramificación

Si las ramas B y C pueden insertarse en el mismo hueco `x → [unión] → y`, aparecen alternativas:

```
x → sub-rama B
x → sub-rama C
x → y
```

Cada alternativa es un **punto de elección**. Se prueba una; si lleva a un callejón sin salida, se vuelve y se prueba la siguiente. Esa es la "rama" de *branch & prune*, y es lo que mantiene al solver exacto: una unión voraz sin retroceso puede atascarse en grafos que sí son hamiltonianos, y entonces solo puede responder `UNKNOWN`.

### Terminación

Mover piezas sin reglas puede ciclar (B le da un tramo a C y C se lo devuelve; una rotación deshace otra). Para garantizar que termina:

1. **Las piezas solo entran a la línea.** Una vez en la línea, un vértice no sale en este intento. La línea solo crece: a lo más `n` inserciones, O(n·m) para toda la fase.
2. **Una rotación solo vale si da un extremo nuevo.** Para cada longitud de la línea se guardan los extremos ya usados; al crecer la línea, se vacía. A lo más `n` extremos por longitud y `n` longitudes: O(n²) rotaciones, O(n³) en total.
3. **Sin movimientos posibles → `UNKNOWN`.** Ahí entra el retroceso, y cada punto de elección recuerda qué alternativas ya probó.

### Poda

Reglas que prueban que no hay ciclo y permiten cortar ramas de la búsqueda:

- **Subárbol con menos de 2 aristas hacia el resto:** el ciclo tiene que entrar y salir de él.
- **Nivel intermedio con un solo vértice:** si un nivel `k ≥ 1` tiene un único vértice y hay niveles más profundos, ese vértice separa el grafo (vértice de corte).
- **Subárbol que no forma una línea:** solo descarta el grafo si además no se le pueden quitar piezas hacia otras ramas (ver el ejemplo `r/a/v/c`).

## Ejemplos

### Grafo de 7 vértices

Aristas: `0-1, 0-5, 0-6, 1-2, 2-3, 3-4, 4-5, 5-6`.

```
nivel 0:          0
nivel 1:    1     5 ┄┄ 6        rama A = 0 → 1 → 2 → 3
nivel 2:    2     4             rama B = 0 → 5 → 4
nivel 3:    3 ┄┄┄┄┘
```

1. Se recorre A. En 3 (nivel 3) hay una adyacencia hacia 4, en B un nivel arriba: se guarda `({before: 2, cur: 3, after: nil}, 3)`.
2. Se sube por B: 4 → 5 → raíz. Caso 1: la línea queda `0 → 1 → 2 → 3 → 4 → 5`, y 5 es vecino de 0.
3. Falta 6, que no está en ninguna de las dos ramas. Es vecino de 5 y de 0, así que se inserta entre ambos: `0 → 1 → 2 → 3 → 4 → 5 → 6 ┄ 0`.

El paso 3 muestra que hace falta considerar más de dos ramas.

### Escalera 2×3

```
t1 ─ t2 ─ t3
|    |    |
b1 ─ b2 ─ b3

t2 <-> t1
t2 <-> t3
t2 <-> b2

t1 <-> b1
t3 <-> b3

b2 <-[adjacent]-> b1
b2 <-[adjacent]-> b3
```

b1 y b3 tienen dos padres posibles cada uno (t1 y b2, t3 y b2). Si se toma b2 como padre de ambos, `Subtree(b2) = {b2, b1, b3}` no puede formar una línea que empiece en b2, porque b1 y b3 no son vecinos. Con t1 y t3 como padres, y las aristas de b2 guardadas como adyacencias, el método funciona:

```
ramas desde t2:   A = t1 → b1      B = t3 → b3      C = b2 (hoja)
```

1. En b1 (nivel 2) hay una adyacencia hacia b2, en C un nivel arriba. Caso 1: la línea queda `t2 → t1 → b1 → b2`.
2. b3 (en B) es vecino de b2, el nuevo final de la línea. Se sube por B: b3 → t3 → raíz. Caso 1 de nuevo: `t2 → t1 → b1 → b2 → b3 → t3 ┄ t2`.

El paso 2 baja un nivel (de b2 a b3), así que se detecta recorriendo desde B o dejando que el extremo mire un nivel abajo. Como se guardan todas las adyacencias, el resultado no depende de qué padre se eligió.

### Grafo `r/a/v/c`: un subárbol que debe ceder piezas

```
          r
       /  |  \
      a   v   c          x ┄ u   (mismo nivel)
      |  / \  |          w ┄ y   (mismo nivel)
      x u   w y

aristas: r-a r-v r-c a-x v-u v-w c-y x-u w-y
```

Aquí cada vértice tiene un solo padre posible. `Subtree(v) = {v, u, w}` no forma una línea que empiece en v, pero el grafo es hamiltoniano: `r → a → x → u → v → w → y → c → r`.

1. En x (nivel 2) hay una adyacencia hacia u, en la rama de v al mismo nivel. Se sube: u → v → raíz. Caso 1: `r → a → x → u → v`.
2. w quedó huérfano debajo de v. El extremo v baja por la arista del árbol: `… → v → w`.
3. Reescaneo: w tiene una adyacencia hacia y, en la rama de c. Se sube: y → c → raíz. Caso 1: `r → a → x → u → v → w → y → c ┄ r`.

Una regla que descartara el grafo solo porque `Subtree(v)` no forma una línea sería incorrecta; hace falta poder quitarle piezas.

## Pendientes

- **Caso 3 sin cola:** tras una inserción del caso 3 (por ejemplo `2 → 4 → 3`) puede no quedar un vértice que cierre hacia la raíz; se resuelve con reemplazos internos, falta formalizarlo.
- **Varias ramas a la vez:** insertar desde B y C en el mismo hueco, y en qué orden probarlas.
- **Dar o tomar:** qué rama queda como línea principal (por ejemplo, conservar la más larga y ceder desde la más corta).
- **Primer padre:** el resultado no debería depender de qué padre se tomó como arista del árbol; hay que verificarlo o probar ambos.
- **Retroceso sobre las uniones:** el borrador retrocede con una búsqueda de caminos que no usa lo que logró la unión. Falta decidir si las alternativas de unión (varias piezas para el mismo hueco) deben ser los puntos de elección, y probar que esa búsqueda sería completa.
- **Grafos con grado promedio cerca de 3:** la unión se atasca y la búsqueda explota. Ideas: empezar la búsqueda desde la línea que dejó la unión, explorar todos los finales alcanzables por rotaciones (como en el método de Pósa) en vez de 6 niveles, y probar la división solo cada cierto número de pasos.
- **Costo de insertar:** cada pasada recorre todos los vértices fuera de la línea y sus piezas, O(n·m) en el peor caso; recorrer solo los niveles recién insertados (el reescaneo del diseño) lo reduciría.
- **Held–Karp:** escribir la solución de referencia (`lib/HamiltonianSolver/heldKarp`, misma firma que los demás) y agregarla al registro de `cmd/bench/solvers.go` para compararla contra `RawSolver` y fuerza bruta.
- **Grafos sin ciclo en los benchmarks:** solo 6 de 440. Opciones: que `bench gen` descarte grafos con vértices de una sola arista, o agregar familias conocidas sin ciclo (como el grafo de Petersen y sus generalizaciones).
- **Costo fijo de `RawSolver`:** construir las listas de adyacencia una vez y hacer la BFS sobre ellas.
- **Medición pendiente:**
  - cuántos puntos de elección visita la búsqueda frente a los caminos que explora V2;
  - en qué densidad cuesta más; en grafos aleatorios suele ser cerca del umbral donde empiezan a existir ciclos, con grado promedio alrededor de ln n.
