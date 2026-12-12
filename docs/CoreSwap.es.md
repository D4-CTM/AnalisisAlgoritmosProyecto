# CoreSwap: Heurística Polinomial para $k$-Clique

Documento técnico de la versión propia implementada en `backend/lib/solvers/clique/coreSwap/` (`v1.go`, `repair.go`, `stats.go`, `debugV1.go`). Para la definición formal del problema, literatura y el algoritmo aceptado por la comunidad (`bronKerbosch`), ver [Clique.md](Clique.md).

---

## 1. La idea en un párrafo (Temática: Cazador de Colusión en el Casino VIP)

En el salón VIP del casino hay $n$ jugadores (vértices), conectados por una arista cuando intercambian señas o cubren apuestas entre sí. Buscamos una **banda de $k$ tramposos** donde todos estén coludidos con todos. A diferencia de `Bron–Kerbosch` (que recorre un árbol recursivo exponencial), **CoreSwap** es un algoritmo **iterativo, sin recursión y estrictamente polinomial** en 4 pasos:

1. **Fase 1a — Poda $(k-1)$-core (`peelKCore`):** cualquiera con menos de $k-1$ cómplices no puede estar en una banda de $k$. Se expulsa en cascada; si quedan $< k$ sospechosos, la mesa está limpia (**certeza del 100%**).
2. **Fase 1b — Cota por coloración voraz en bits (`greedyColorCount`):** intenta repartir los sospechosos sobrevivientes en menos de $k$ "mesas" sin amigos en la misma mesa. Si $< k$ colores bastan, por principio del palomar no puede haber una $k$-clique (**certeza del 100%**).
3. **Fase 2 — Construcción voraz por soporte común (`buildGreedy`):** prueba hasta `MAX_STARTS = 32` semillas de mayor grado en el núcleo, sumando en cada paso al candidato que comparte más vecinos dentro del grupo candidato usando `AND` + `bits.OnesCount64`.
4. **Fase 3 — Reparación local `1-swap` con memoria tabú y aspiración (`repairClique`):** si la fase voraz se atasca en una clique maximal trampa de tamaño $< k$, busca un vértice externo *1-missing* (conectado a todos los miembros excepto **uno**), expulsa al bloqueador a una lista tabú por `TABU_TENURE = 7` pasos (con excepción si el intercambio completa de inmediato la $k$-clique) y reintenta expandir, hasta `MAX_REPAIR_STEPS = 64` pasos.

---

## 2. Por qué es distinto al algoritmo de la comunidad

| Aspecto | Comunidad: `Bron–Kerbosch` (`v1`/`v2`) | Propio: `CoreSwap` (`v1`) |
| --- | --- | --- |
| Estrategia | Backtracking recursivo sobre conjuntos $(R, P, X)$ con pivoteo de Tomita y *d-ordering* | Iterativo polinomial: filtros exactos de "NO" + voraz por soporte en bits + búsqueda local `1-swap` |
| Cuando responde `true` | Garantiza clique válida de tamaño $k$ | Garantiza clique válida de tamaño $k$ (**0 falsos positivos**) |
| Cuando responde `false` | Prueba exacta de que **no existe** $k$-clique | Prueba exacta si falló en Fase 1a (`kcore`) o 1b (`coloring`); en Fases 2–3 significa *"no se encontró"* |
| Peor caso | Exponencial: $O(n \cdot w \cdot 3^{n/3})$ | **Polinomial:** $O(n \log n + (S + R) \cdot k \cdot n \cdot w)$ |
| Por qué usar `BitMapGraph` | Intersecciones $P \cap N(v)$ de 64 en 64 bits | Mismo `uint64` bitset para grados, conflictos de color, soporte común y detección de *1-missing* |

---

## 3. Derivación de $T(n)$ línea por línea sobre el código en Go

Sea $n = \text{verts}$ (`g.Vertices()`), $m = \text{edges}$ (`g.Edges()`), $w = \lceil n / 64 \rceil$ (`words := (verts + 63) / 64`), $k$ el tamaño objetivo de clique, $S = \min(\text{aliveCount}, 32)$ (`MAX_STARTS = 32`) y $R = 64$ (`MAX_REPAIR_STEPS = 64`).

### 3.1 Preprocesamiento (`v1.go`, líneas 24–62)
- Validaciones iniciales y `ctx.Err()`: $O(1)$.
- `graph.ToBitMap(g)`: $O(1)$ si el grafo ya es `*graph.BitMapGraph` (como en el CLI de benchmarks); $O(n + m)$ si proviene de matriz o lista.
- `bmg.Validate()`: verifica la longitud `verts * words` en $O(1)$.

### 3.2 Fase 1a: `peelKCore` (`v1.go`, líneas 174–215)
1. **Conteo inicial de grados (líneas 179–191):** bucle `for v := range verts` con bucle interno `for i := range words` ejecutando `bits.OnesCount64`.
   $$T_{\text{deg}}(n) = \Theta(n \cdot w)$$
2. **Poda en cascada (líneas 194–212):** cada vértice entra a `queue` a lo sumo una vez ($|queue| \le n$). Para cada vértice extraído $u$, recorre sus $w$ palabras (`rows[...] & alive[w]`) y por cada bit encendido (`bits.TrailingZeros64`) decrementa `deg[nb]`. En total entre todas las iteraciones, la suma de palabras inspeccionadas es $\le n \cdot w$ y la suma de bits procesados es $\le 2m$.
   $$T_{\text{peel}}(n) = O(n \cdot w + m) = O(n \cdot w)$$

### 3.3 Ordenamiento de semillas (`v1.go`, líneas 75–98)
- Extraer hasta $n$ vértices vivos desde `alive` con `bits.TrailingZeros64`: $O(w + n)$.
- `slices.SortFunc(seeds, ...)`: ordenamiento en Go ($O(a \log a)$ sobre `aliveCount <= n`), acotado por $O(n \log n)$.

### 3.4 Fase 1b: `greedyColorCount` (`v1.go`, líneas 219–254)
- Itera sobre `order` (a lo sumo $n$ vértices).
- Para cada vértice $v$, prueba las clases de color ya abiertas `c < colorsUsed`. Como la función retorna `k` inmediatamente si intenta abrir un $k$-ésimo color (líneas 244–246), siempre se cumple `colorsUsed <= k - 1`.
- Revisar conflicto contra una clase `c` recorre a lo sumo $w$ palabras `uint64` (`colorBits[...] & rows[...] != 0`).
  $$T_{\text{color}}(n) = O(n \cdot k \cdot w)$$

### 3.5 Fase 2: `buildGreedy` (`v1.go`, líneas 123–150 y 258–312)
- El bucle principal en `SolverV1` ejecuta `buildGreedy` como máximo $S = \min(\text{aliveCount}, \text{MAX\_STARTS}) \le 32$ veces.
- Dentro de `buildGreedy`:
  1. Inicializar `cands` con `alive & rows[seed]`: $O(w)$.
  2. Bucle `for len(picked) < k && candCount >= k - len(picked)`: ejecuta a lo sumo $k - 1$ iteraciones.
  3. En cada iteración, recorre todos los bits encendidos en `cands` (a lo sumo $n$ vértices) y calcula `support = Σ OnesCount64(cands[i] & rows[v][i])` en $O(w)$ cada uno: $O(n \cdot w)$.
  4. Actualiza `cands` intersectando con `rows[best]` en $O(w)$.
- Costo de una corrida de `buildGreedy`: $O(k \cdot n \cdot w)$.
- Costo total de Fase 2:
  $$T_{\text{greedy}}(n) = O(S \cdot k \cdot n \cdot w)$$

### 3.6 Fase 3: `repairClique` (`repair.go`, líneas 20–235)
- El bucle `for step := 1; step <= MAX_REPAIR_STEPS; step++` ejecuta como máximo $R = 64$ iteraciones.
- En cada iteración `step`:
  1. `commonNeighbors`: intersecta hasta $k$ filas de `w` palabras $\rightarrow O(k \cdot w)$.
  2. Bucle de extensión voraz (`pickBestCandidate` mientras `len(clique) < k`): llama a `pickBestCandidate` ($O(n \cdot w)$) como máximo $k$ veces en esa iteración (una por cada vértice agregado antes de llegar a $k$ o quedarse sin candidatos) $\rightarrow O(k \cdot n \cdot w)$.
  3. Búsqueda de *1-missing*: recorre `alive &^ inClique` (a lo sumo $n$ vértices `u`).
     - `findSingleBlocker`: revisa a lo sumo `len(clique) < k` miembros $\rightarrow O(k)$ por candidato, es decir $O(n \cdot k)$.
     - `swapUnlocksCompletion` (criterio de aspiración cuando `u` está en tabú): revisa hasta $w$ palabras contra $< k$ miembros $\rightarrow O(k \cdot w)$ por candidato en tabú, acotado por $O(n \cdot k \cdot w)$.
- Costo total de Fase 3:
  $$T_{\text{repair}}(n) = O(R \cdot k \cdot n \cdot w)$$

### 3.7 Expresión final $T(n)$ en Go

Sumando las 4 fases:

$$T_{\text{CoreSwap}}(n) = \Theta(n \cdot w) + O(n \log n) + O(n \cdot k \cdot w) + O(S \cdot k \cdot n \cdot w) + O(R \cdot k \cdot n \cdot w)$$

Factorizando los términos dominantes (con $S \le 32$, $R = 64$ y $w = \lceil n/64 \rceil$):

$$T_{\text{CoreSwap}}(n) = O\!\left(n \log n + (S + R) \cdot k \cdot n \cdot \left\lceil \frac{n}{64} \right\rceil\right)$$

- **Para $k$ fijo** (por ejemplo $k = 5$ en la mesa del casino): $T(n) = \Theta(n^2 / 64)$ en el peor caso, con constante práctica reducida por la representación en palabras de 64 bits.
- **Para $k = \Theta(n)$**: $T(n) = O(n^3 / 64)$.
- **Espacio auxiliar:** $O(k \cdot w + n)$, sin asignaciones recursivas.

---

## 4. Resultados experimentales reales (`docs/benchmark/`)

Todos los benchmarks se corrieron con la herramienta CLI (`backend/src/cmd`) usando semillas fijas y bitmaps (`-timeout-on`):

| Conjunto | Parámetros | Solver | Casos | Mediana (µs) | Promedio (µs) | Máximo (µs) | Acierto vs exacto |
| --- | --- | --- | ---: | ---: | ---: | ---: | --- |
| `cliqueDefault` | `n=14..24`, `d=0.25..0.65`, `k=5`, `-seed 1` | `bronKerbosch` | 200 | 0.71 | 0.97 | 13.75 | Exacto (168 sí / 32 no) |
| | | `bronKerboschV2` | 200 | 3.27 | 3.69 | 23.42 | Exacto (168 sí / 32 no) |
| | | **`coreSwap`** | 200 | **1.62** | **2.40** | 22.96 | **200/200 (0 FP, 0 FN)** |
| `cliqueHard` | `n=40..60`, `d=0.35..0.55`, `k=7`, `-seed 2` | `bronKerbosch` | 100 | 2.98 | 4.31 | 20.12 | Exacto (81 sí / 19 no) |
| | | `bronKerboschV2` | 100 | 11.04 | 11.95 | 30.17 | Exacto (81 sí / 19 no) |
| | | **`coreSwap`** | 100 | **3.38** | **5.68** | **18.92** | **100/100 (0 FP, 0 FN)** |
| `cliqueScaling` | `n=70..100`, `d=0.45..0.60`, `k=14`, `-seed 3` | `bronKerbosch` | 60 | 76.02 | 104.87 | 497.88 | Exacto (29 sí / 31 no) |
| | | `bronKerboschV2` | 60 | 95.77 | 132.98 | 454.92 | Exacto (29 sí / 31 no) |
| | | **`coreSwap`** | 60 | **24.31** | **20.39** | **44.50** | **60/60 (0 FP, 0 FN)** |
| `cliqueStress` | `n=110..150`, `d=0.62..0.75`, `k=18`, `-seed 4` | `bronKerbosch` | 30 | 5,768.06 | 14,152.95 | 98,406.67 | Exacto (18 sí / 12 no) |
| | | `bronKerboschV2` | 30 | 6,564.60 | 16,220.37 | 99,679.42 | Exacto (18 sí / 12 no) |
| | | **`coreSwap`** | 30 | **26.52** | **34.67** | **82.50** | **30/30 (0 FP, 0 FN)** |

### Desglose de fases (`CORE_SWAP_STATS=1`)
- En `cliqueScaling` (`60` grafos, `k=14`): `29` grafos resueltos en Fase 2 (`greedy`), `31` llegaron a Fase 3 (`repair`, acumulando `114` pasos y `83` swaps aplicados) sin ningún falso positivo.
- En grafos bipartitos o dispersos (como $K_{4,4}$ o los 14 casos negativos de `cliqueDefault`), Fase 1a (`kcore`) y Fase 1b (`coloring`) certifican el `"NO"` en microsegundos sin entrar a buscar cliques.

---

## 5. Guion sugerido para la exposición (20 minutos)

1. **0:00 – 3:00 | Problema y variaciones:** definir $k$-Clique (NP-completo), Clique Máxima (NP-hard), Clique Maximal y la dualidad con Conjunto Independiente ($\bar{G}$). Explicar la verificación en $O(k^2)$.
2. **3:00 – 5:00 | Por qué el enfoque y temática Casino VIP:** presentar el *Cazador de Colusión en la Mesa VIP* ($N$ jugadores, aristas por señas/apuestas, sindicato de $k=5$ tramposos) y por qué `BitMapGraph` convierte intersecciones de vecindades en operaciones `AND` de 64 bits.
3. **5:00 – 11:00 | Algoritmo de la comunidad vs. Algoritmo propio:**
   - Mostrar `Bron–Kerbosch` v1 (pivote Tomita) y v2 (degeneración de Eppstein).
   - Explicar las 4 fases propias de `CoreSwap`: $(k-1)$-core $\rightarrow$ cota por coloración en bits $\rightarrow$ voraz por soporte común $\rightarrow$ reparación `1-missing` con tabú y aspiración. Destacar honestamente la diferencia entre `"no existe"` (Fase 1) y `"no se encontró"` (Fases 2–3).
4. **11:00 – 16:00 | Derivación de $T(n)$ en Go y Benchmarks:** mostrar la ecuación $T(n)$ directo sobre `v1.go` y `repair.go` y comparar con la tabla de `cliqueScaling` / `cliqueStress` (cómo `Bron–Kerbosch` salta a ~14–16 ms promedio y ~99 ms máximo mientras `CoreSwap` se queda en ~34 µs).
5. **16:00 – 20:00 | Demo en vivo:**
   ```bash
   # Terminal 1: levantar el servidor HTTP
   cd backend && make run web

   # Terminal 2: correr el escenario Casino VIP (CoreSwap vs Bron-Kerbosch v2)
   curl "http://localhost:5461/api/clique/casino?solver=coreSwap"
   curl "http://localhost:5461/api/clique/casino?solver=bk2"

   # Bonus: correr el CLI con estadísticas por fase en tiempo real
   CORE_SWAP_STATS=1 go run ./src/cmd -problem clique -graphs 0 -k 14 \
     -graph-output ../docs/benchmark/cliqueScaling.jsonl \
     -csv-output /tmp/demo.csv -solvers coreSwapDebug
   ```
