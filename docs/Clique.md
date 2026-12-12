# Problema de la Clique ($k$-Clique)

> [!QUESTION]
> Dado un grafo no dirigido $G = (V, E)$ y un entero $k \ge 1$, ¿existe un subconjunto de $k$ nodos tal que cada par de nodos en el conjunto esté conectado por una arista?

## Definición

- **Clique (camarilla):** subconjunto de vértices $C \subseteq V$ cuyo subgrafo inducido es completo; es decir, para todo par $u, v \in C$ con $u \ne v$ se cumple $(u, v) \in E$.
- **$k$-Clique (decisión):** decidir si existe una clique de tamaño al menos $k$. Es un problema **NP-completo**.
- **Clique máxima (optimización):** hallar $\omega(G)$, el mayor tamaño de clique presente en $G$. Es **NP-hard**.
- **Clique maximal:** clique que no puede extenderse añadiendo otro vértice de $V$. Toda clique máxima es maximal, pero no toda clique maximal es máxima.
- **Dualidad con Conjunto Independiente:** un conjunto $C$ es una clique en $G$ si y solo si $C$ es un conjunto independiente en el grafo complemento $\bar{G}$.

Verificar una solución propuesta es sencillo: dada una lista de $k$ vértices, basta comprobar en $O(k^2)$ que no haya repetidos y que existan las $\binom{k}{2} = \frac{k(k-1)}{2}$ aristas entre ellos. Por eso $k$-Clique pertenece a $\mathcal{NP}$.

## Caso de aplicación del proyecto (Cazador de Colusión en el Casino VIP)

Para conectar el problema con la temática de **Casino** del equipo, modelamos la detección de bandas de colusión en un salón VIP:

- Cada **vértice** representa un jugador VIP en las mesas (p. ej. *Ace*, *BluffBella*, *RoyalRex*, *MartingaleMia*, *QueenQuinn*, *StackSam*).
- Existe una **arista no dirigida** entre dos jugadores cuando comparten mesas con frecuencia, se cubren apuestas o intercambian señas.
- Buscar una **$k$-Clique** (por defecto $k = 5$) equivale a detectar un **sindicato de $k$ tramposos** donde absolutamente **todos están coludidos entre sí** ($\binom{5}{2} = 10$ vínculos mutuos activos).

Los solvers implementados en Go (`bronKerbosch` y `coreSwap`) son completamente generales para cualquier grafo no dirigido y cualquier $k \ge 1$, y además alimentan el endpoint `GET /api/clique/casino` (`backend/lib/solvers/clique/casino.go`) para la demostración visual.

> Documentación detallada de la heurística propia, derivación línea por línea de $T(n)$ en Go, resultados experimentales y guion de exposición: [CoreSwap.es.md](CoreSwap.es.md).

## Historia breve y revisión de literatura

| Año | Autor | Aporte |
| --- | --- | --- |
| 1930 | Frank P. Ramsey | Teorema de Ramsey: todo grafo suficientemente grande contiene una clique o un conjunto independiente de tamaño $k$. |
| 1941 | Pál Turán | Teorema de Turán: máximo número de aristas que puede tener un grafo sin contener una $(k+1)$-clique. |
| 1965 | Moon y Moser | Demuestran que un grafo de $n$ vértices tiene a lo sumo $3^{n/3}$ cliques maximales. |
| 1972 | Richard Karp | Incluye `CLIQUE` entre sus 21 problemas NP-completos (por reducción polinomial desde 3-SAT). |
| 1973 | Coen Bron y Joep Kerbosch | Algoritmo recursivo **Bron–Kerbosch** con pivoteo para enumerar cliques maximales; estándar de facto de la comunidad. |
| 1990 | Randy Carraghan y Panos Pardalos | Algoritmo exacto *branch-and-bound* basado en ordenamiento por grados y poda por tamaño restante. |
| 1999 | Johan Håstad | Demuestra que Clique máxima es **inaproximable** dentro de un factor $n^{1-\epsilon}$ en tiempo polinomial salvo que $\mathcal{NP} = \mathcal{ZPP}$. |
| 2006 | Etsuji Tomita, Akira Tanaka y Haruhisa Takahashi | Prueban formalmente que Bron–Kerbosch con selección de pivote que maximiza $\|P \cap N(u)\|$ alcanza el peor caso óptimo $O(3^{n/3})$. |
| 2010 | David Eppstein, Maarten Löffler y Darren Strash | Combinan Bron–Kerbosch con ordenamiento por degeneración ($d$-ordering), logrando $O(d \cdot n \cdot 3^{d/3})$ en grafos dispersos. |

## Conceptos clave

### Condición necesaria por grado y $(k-1)$-core

Todo vértice que pertenezca a una $k$-clique debe estar conectado al menos con los otros $k - 1$ vértices de la clique, por lo que su grado debe cumplir $\deg(v) \ge k - 1$.

- **Filtro inicial ($O(n \cdot w)$):** descartar cualquier vértice con $\deg(v) < k - 1$ antes de iniciar la búsqueda. Si quedan menos de $k$ vértices, no existe $k$-clique.
- **Poda en cascada por $(k-1)$-core:** al descartar un vértice, el grado efectivo de sus vecinos disminuye; repetir en cascada puede probar en tiempo polinomial que el grafo no contiene ninguna $k$-clique.

### Intersección de vecindades con `BitMapGraph`

En `backend/lib/structures/graphs/graph/bitmap.go`, cada vértice $v$ almacena su vecindad $N(v)$ como un arreglo compacto de $w = \lceil n / 64 \rceil$ palabras `uint64`.

Operar sobre conjuntos de candidatos $P$ mediante bitsets reduce cada intersección $P \cap N(v)$ y cada conteo $|P \cap N(v)|$ a un bucle de $w$ operaciones de máquina (`AND` bit a bit + `bits.OnesCount64`), procesando 64 vértices por iteración.

### Algoritmo aceptado por la comunidad: Bron–Kerbosch con pivote (Tomita)

El algoritmo mantiene tres conjuntos disjuntos:

- $R$: vértices ya incluidos en la clique en construcción.
- $P$: candidatos conectados con **todos** los vértices de $R$.
- $X$: vértices ya explorados (excluidos para evitar cliques duplicadas).

En cada paso recursivo:

1. **Poda por tamaño:** si $|R| + |P| < k$, ninguna rama descendiente puede alcanzar tamaño $k$, así que se corta la búsqueda.
2. **Caso base adelantado:** si $|R| = k - 1$ y $|P| \ge 1$, cualquier vértice de $P$ completa de inmediato una $k$-clique válida.
3. **Pivoteo de Tomita:** se elige $u \in P \cup X$ que maximice $|P \cap N(u)|$. Toda clique maximal que extienda a $R$ debe contener al menos un vértice en $P \setminus N(u)$, por lo que solo se ramifica sobre los candidatos no adyacentes a $u$.
4. **Recursión:** para cada $v \in P \setminus N(u)$, se llama recursivamente con $R \cup \{v\}$, $P \cap N(v)$ y $X \cap N(v)$; al volver, $v$ pasa de $P$ a $X$.

#### Análisis $T(n)$ de la implementación en Go (`bronKerbosch/v1.go`)

Sea $n = |V|$ y $w = \lceil n / 64 \rceil$ el número de palabras de 64 bits por fila del `BitMapGraph`:

- **Preprocesamiento (`SolverV1`):** convertir a `BitMapGraph` (si ya es bitmap es $O(1)$) y contar grados de los $n$ vértices recorriendo sus filas toma $T_{\text{prep}}(n) = \Theta(n \cdot w) = \Theta(n^2 / 64)$.
- **Trabajo por nodo del árbol recursivo (`search`):**
  - `choosePivot` recorre $|P \cup X| \le n$ vértices y calcula $|P \cap N(u)|$ en $O(w)$ cada uno: $O(n \cdot w)$.
  - Construir `cands = P \ N(pivot)` y cada intersección `nextP = P ∩ N(v)`, `nextX = X ∩ N(v)` cuesta $O(w)$ por candidato.
- **Número de nodos del árbol recursivo:** por el teorema de Tomita et al. (2006), el número de llamadas recursivas en el peor caso está acotado por $O(3^{n/3})$ (y cuando $k$ es pequeño y fijo, acotado también por $O(\binom{n}{k})$).
- **Complejidad total en Go:**

$$T_{\text{BK-v1}}(n) = O\!\left(n \cdot \left\lceil\frac{n}{64}\right\rceil \cdot 3^{n/3}\right)$$

Con memoria auxiliar $O(k \cdot \lceil n/64 \rceil)$ preasignada en `pPool`, `xPool` y `cPool` (cero asignaciones dinámicas durante la recursión).

#### Optimización en Go (`bronKerbosch/v2.go`): $(k-1)$-core y ordenamiento por degeneración

`SolverV2` aplica el refinamiento de **Eppstein, Löffler y Strash (2010)** en dos pasos antes de invocar `bkSolver.search`:

1. **Poda en cascada por $(k-1)$-core (`kCoreDegeneracyOrder`):** elimina iterativamente todo vértice con grado $< k - 1$ y actualiza el grado de sus vecinos vivos. Si sobreviven menos de $k$ vértices, devuelve `false` en tiempo polinomial $O(n \cdot w + m)$.
2. **Ordenamiento por degeneración (*d-ordering* de Matula–Beck):** ordena los vértices del núcleo por grado mínimo sucesivo. Cada vértice $v$ tiene a lo sumo $d$ vecinos posteriores en el orden ($d$ es la degeneración del núcleo), por lo que cada subproblema raíz sobre $P_1 = \text{after} \cap N(v)$ tiene tamaño $\le d$ en lugar de $n$.

$$T_{\text{BK-v2}}(n) = O\!\left(n \cdot w + d \cdot n \cdot w \cdot 3^{d/3}\right), \quad w = \left\lceil\frac{n}{64}\right\rceil$$

## Solvers del proyecto

| Solver | Paquete (`backend/lib/solvers/clique/`) | Tipo | Estado | Peor caso |
| --- | --- | --- | --- | --- |
| Bron–Kerbosch v1 (pivote Tomita) | `bronKerbosch` | Exacto (*community accepted*) | Implementado | $O(n \cdot \lceil n/64 \rceil \cdot 3^{n/3})$ |
| Bron–Kerbosch v2 (degeneración + $k$-core) | `bronKerbosch` | Exacto optimizado | Implementado | $O(d \cdot n \cdot \lceil n/64 \rceil \cdot 3^{d/3})$ |
| CoreSwap v1 ($(k-1)$-core + coloración + voraz + `1-swap` tabú) | `coreSwap` | Heurístico propio | Implementado (`v1` + `debug_v1`) | Polinomial $O(n \log n + (S + R) \cdot k \cdot n \cdot \lceil n/64 \rceil)$ |

### Integración con el proyecto

- **Generador de grafos:** `creator.Clique` / `creator.CliqueWith` (`backend/lib/structures/graphs/creator/clique.go`).
- **Benchmark CLI:** `-problem clique` (`backend/src/cmd/clique/`), con reportes reproducibles en `docs/benchmark/`.
- **API HTTP:** `POST /api/graph/clique`, `PUT /api/graph/:graphType/clique[/:solver]` y `GET /api/clique/casino` (`backend/src/web/routes/clique.go`).
