# Branch & Prune: la idea

El concepto central del solver de ciclo hamiltoniano *branch & prune*, qué hace la v1 con él y dónde se queda corta. [English](BranchPruneIdea.md). Función por función: [BranchPruneImplementation.md](BranchPruneImplementation.md). Conceptos base (Dirac, Chvátal, rotaciones de Pósa): [HamiltonianCycle.md](HamiltonianCycle.md).

## En un párrafo

Se arma un árbol BFS desde una raíz. Un ciclo hamiltoniano cortado en la raíz es una sola línea, y en el árbol aparece como dos ramas que bajan desde la raíz y se encuentran abajo. El solver intenta convertir el árbol en esa línea repitiendo tres pasos:

1. **Tomar** tramos de otras ramas.
2. **Dar** a otras ramas los vértices que una toma dejó sueltos.
3. **Rotar** (Pósa) cuando no queda otra opción.

Termina cuando el árbol es una sola línea que pasa por todos los vértices y cuyos extremos son vecinos: ese es el ciclo. Cuando los tres pasos se atascan en una línea que no cierra, una **reparación** cambia dos aristas de la línea a la vez, y los vértices de grado 2 pueden probar que no hay ciclo.

## El ciclo como una línea

Si se corta una de las dos aristas de la raíz en el ciclo, este queda como una línea que empieza en la raíz y termina en uno de sus vecinos, que está en el **nivel 1** del BFS. En el árbol, la línea baja por una rama y sube por la otra.

```
        0                       0 ─ 1 ─ 2 ─ 3 ─ 4 ─ 5
       / \                      └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘
      1   5          →
      |   |                     baja: 0 → 1 → 2 → 3
      2   4                     sube: 3 → 4 → 5, y 5 es vecino de 0
       \ /
        3
```

Qué guarda el árbol:

- **Aristas del árbol:** cada vértice cuelga de un solo padre, el primero que encontró el BFS.
- **Aristas cruzadas:** todas las demás aristas del grafo (`┄` en los dibujos). Son las que usan los movimientos para reconectar.
- **Ramas:** en cada bifurcación empieza una rama nueva, así que una rama es un tramo sin bifurcaciones. Los movimientos cortan y unen ramas.

## Los tres pasos

### 1. Tomar

Un vértice `v` de la rama A mira a sus vecinos en otras ramas. Si un tramo de la rama B cabe junto a `v`, A lo toma.

**Entre `v` y su padre `p`** (o su hijo): `p` es vecino de `f` en B, `v` es vecino de `a` en B, y `f … a` es un tramo de B.

```
antes                                  después

A:   p ─────────────── v               A:   p ─ f ─ … ─ a ─ v
     ┊                 ┊       →
B:   … ─ f ─ … ─ a ─ resto             B:   …               resto  ← ahora es una pieza suelta
```

**Debajo de una hoja `v`:** `v` es vecino de `a` en B. Se cuelga debajo de `v` el tramo que arrastra `a`: hacia abajo hasta el final de su cadena si `a` tiene hijos, o hacia arriba hasta la cabeza de su rama si `a` es hoja.

```
A:   … ─ v                             A:   … ─ v ─ a ─ … ─ cola
         ┊                     →
B:   … ─ a ─ … ─ cola                  B:   …
```

Son los casos 1 a 3 del diseño ([abajo](#el-diseño-original-y-qué-conservó-la-v1)): insertar un tramo de B junto a `v`, de un lado o del otro.

### 2. Dar

Lo que colgaba debajo de un tramo tomado queda sin lugar: una **pieza suelta**. Las piezas vuelven al árbol de la misma forma: entre dos vértices vecinos del árbol que ambos tocan, o debajo de una hoja.

```
pieza:  t ─ … ─ e                      p ─ e ─ … ─ t ─ x
        ┊       ┊              →
árbol:  x ───── p   (p padre de x)
```

Una pieza que no cabe en ningún lado se queda suelta por ahora.

### 3. Rotar

Cuando no funciona ninguna toma ni entrega, se cambia el extremo de la línea sin cambiar sus vértices. Una rotación de Pósa: si el extremo `c` es vecino de un vértice anterior `b`, se invierte el tramo después de `b`.

```
a → b → x → y → c      (c vecino de b)     →     a → b → c → y → x      nuevo extremo: x
```

El nuevo extremo tiene otros vecinos; quizá alguno es una pieza, o el otro extremo.

La v1 rota en dos lugares:

- **Durante el recorrido:** una hoja atascada prueba una rotación y solo la conserva si después se puede tomar algo.
- **Al final:** una búsqueda sobre todos los pares de extremos alcanzables con rotaciones. Cuelga una pieza en cualquier extremo que toque una, y cuando todos los vértices están en la línea, rota hasta que los extremos sean vecinos.

### 4. Reparar: cuando la línea no cierra

Los pasos anteriores son voraces, así que la línea puede fijar aristas que el ciclo no usa. Una rotación cambia una arista y siempre mueve un extremo, así que no puede deshacerlo. La reparación primero revisa si se puede probar un "no", y luego prueba movimientos que cambian **dos** aristas en cualquier parte de la línea, desde cada línea que alcanzan las rotaciones:

- **Probar el "no".** Un vértice con 2 aristas debe usar ambas. Cuando un vértice tiene 2 aristas forzadas, las demás no se pueden usar, lo que puede dejar a un vecino con 2 aristas, y así sucesivamente. Si un vértice queda con menos de 2 aristas, con más de 2 forzadas, o las forzadas cierran un ciclo que deja vértices fuera, no hay ciclo hamiltoniano.
- **Tomar dentro de una rama (`flip`).** En `a → b → … → c → d` con `a ┄ c`, se invierte `b … c`. Si `b ┄ d`, la cadena queda entera; si no, `d` y lo que sigue quedan como pieza, para darla después.

  ```
  a → b → x → c → d      (a ┄ c, b ┄ d)     →     a → c → x → b → d      los dos extremos no cambian
  ```

- **Intercambiar las colas de las mitades (`swapTails`).** El mismo movimiento a través de la raíz: `u` (hijo de `p`) en una mitad toca a `q` (padre de `w`) en la otra. `u` y su cola pasan debajo de `q`, y `w` y su cola debajo de `p`.

  ```
  … u ─ p ─ … ─ raíz ─ … ─ q ─ w …      (u ┄ q, p ┄ w)     →     … u ─ q ─ … ─ raíz ─ … ─ p ─ w …
  ```

- **Unir piezas.** Dos piezas cuyos extremos se tocan pasan a ser una antes de darlas. Una cadena de vértices de grado 2 puede quedar partida en dos piezas que solo caben juntas en la línea.

## La corrida completa

```
árbol BFS
   │
   ├─► tomar ─► dar ─┐   se repite mientras algo se mueva (a lo más n pasadas)
   │◄────────────────┘
   │
cortar las bifurcaciones   el árbol queda como una línea por la raíz, más piezas sueltas
   │
   ├─► rotar hasta que un extremo toque una pieza, colgarla ahí, dar ─┐   a lo más n vueltas
   │◄─────────────────────────────────────────────────────────────────┘
   │
rotar hasta que los extremos sean vecinos ─► ciclo
   │
reparar: unir piezas ─► probar el "no" ─► tomar dentro de una rama / intercambiar colas, en cada línea que alcanzan las rotaciones ─► ciclo, o "no se encontró"
```

## Ejemplos

Todos los ejemplos están en `docs/benchmark/branchPrune.jsonl` (`graph_type` es el nombre), con las etiquetas cambiadas para que la raíz sea el vértice 0. Los árboles de abajo son los estados reales por los que pasa la v1.

```bash
cd backend
make run cmd ARGS="-graphs 0 -graph-output ../docs/benchmark/branchPrune.jsonl -csv-output ../docs/benchmark/branchPrune.csv -solvers held,brute,branch"
```

### `seven`: basta con tomar

```mermaid
graph LR
  0 --- 1 --- 2 --- 3 --- 4 --- 5 --- 6
  0 --- 5
  0 --- 6
```

```
BFS                          toma debajo de 3 (4 es hoja: sube          toma debajo de 5
                             hasta la cabeza de su rama, 5)
0                            0                                         0
├─ 1 ─ 2 ─ 3   3 ┄ 4         ├─ 1 ─ 2 ─ 3 ─ 4 ─ 5   5 ┄ 6              └─ 1 ─ 2 ─ 3 ─ 4 ─ 5 ─ 6
├─ 5 ─ 4       5 ┄ 6         └─ 6                                      6 ┄ 0: ciclo
└─ 6
```

### `ravc`: una rama que debe ceder piezas

```
          r
       /  |  \
      a   v   c          x ┄ u   (mismo nivel)
      |  / \  |          w ┄ y   (mismo nivel)
      x u   w y
```

El subárbol de `v` no puede ser una línea que empiece en `v`, y aun así el grafo es hamiltoniano. El recorrido por `a`:

1. La hoja `x` es vecina de `u` (una hoja): `r → a → x → u`. A `v` le queda un solo hijo, `w`.
2. La hoja `u` es vecina de `v`, que tiene un hijo: toma `v` hasta su cola, y queda `r → a → x → u → v → w`.
3. La hoja `w` es vecina de `y` (una hoja): toma `y` hasta la cabeza de su rama, `c`, y queda `r → a → x → u → v → w → y → c`. `c ┄ r` cierra el ciclo.

### `ladder2x3`: no hacen falta reglas de niveles

```
t1 ─ t2 ─ t3          raíz t2
|    |    |           BFS: t2 → t1 → b1,  t2 → t3 → b3,  t2 → b2
b1 ─ b2 ─ b3
```

`b1` toma a `b2`, y después `b2` toma `b3` hasta `t3`: `t2 → t1 → b1 → b2 → b3 → t3 ┄ t2`. El diseño temía que hiciera falta mirar un nivel abajo; la v1 toma por cualquier arista cruzada, así que los niveles no importan.

### `extension`: cortar bifurcaciones y colgar piezas

```mermaid
graph LR
  0 --- 1
  0 --- 2
  0 --- 5
  1 --- 3
  1 --- 4
  2 --- 4
  3 --- 5
```

```
tras tomar y dar        cortar y dar              el extremo raíz toca 5:      rotar el extremo 2 sobre la raíz
                                                  5 cuelga de la raíz,
                                                  la pieza 3 va debajo de 5
0                       0                         0                            0
└─ 1                    └─ 1 ─ 4 ─ 2              ├─ 1 ─ 4 ─ 2                 ├─ 5 ─ 3
   ├─ 3 ─ 5                                       └─ 5 ─ 3                     └─ 2 ─ 4 ─ 1
   └─ 4 ─ 2             pieza: 3 ─ 5
                                                  línea 2-4-1-0-5-3,           los extremos 3 y 1 son
                                                  los extremos no cierran      vecinos: ciclo
```

### `closingSearch`: todo en la línea, extremos separados

```
tomar y dar deja la línea   0 ─ 1 ─ 2 ─ 3 ─ 4 ─ 5         los extremos 0 y 5 no son vecinos

dividir en la raíz por 4    0 ─ 1 ─ 2 ─ 3                 extremos 3 y 5
                            0 ─ 4 ─ 5

rotar el extremo 3 sobre    0 ─ 3 ─ 2 ─ 1                 los extremos 1 y 5 son vecinos:
la raíz                     0 ─ 4 ─ 5                     ciclo 0-4-5-1-2-3-0
```

### Tira y afloja

`tugOfWar` (12 vértices, todos con 2 o 3 aristas) es hamiltoniano, y solo tomar, dar y rotar no lo encuentran desde la raíz 0.

```
BFS desde 0
0
├─ 3 ─ 5 ─ 1             1 ┄ 9, 1 ┄ 10
├─ 4
│  ├─ 2 ─ 10
│  └─ 7 ─ 11             7 ┄ 8, 11 ┄ 9
└─ 8 ─ 6 ─ 9
```

Después de la primera pasada, el recorrido armó una sola rama larga:

```
0
├─ 3 ─ 5
└─ 4 ─ 2 ─ 10 ─ 1 ─ 9 ─ 6 ─ 8 ─ 7 ─ 11
```

Desde ahí, cada pasada hace los mismos dos movimientos: la hoja 5 toma el tramo `1 … 11`, y luego la hoja 10 lo recupera. Cada pasada informa un movimiento, así que el ciclo corre las 12 pasadas y termina donde empezó. La línea final es `5-3-0-4-2-10-1-9-6-8-7-11`; sus extremos 5 y 11 no son vecinos, y ninguna cadena de rotaciones los vuelve vecinos. Un ciclo real es `0-3-5-1-10-2-4-7-11-9-6-8-0`: la línea usa las aristas `1-9` y `8-7`, donde el ciclo necesita `5-1`, `4-7`, `11-9` y `8-0`. Desde cualquier raíz que no sea 0 u 8, tomar, dar y rotar lo encuentran.

La reparación lo encuentra desde 0 con una toma dentro de una rama. En la cadena `0 → 4 → … → 8 → 7`, 0 toca a 8 y 4 toca a 7, así que invertir `4 … 8` da `5-3-0-8-6-9-1-10-2-4-7-11` sin cambiar los extremos. Después una rotación (5 sobre 1, a través de la raíz) da `9-6-8-0-3-5-1-10-2-4-7-11`, cuyos extremos 9 y 11 son vecinos. Desde la raíz 8 la línea atascada está a una rotación de esta, así que la misma toma funciona ahí.

### Sin ciclo: `twoTriangles`, `petersen`, `k4`

- `twoTriangles` (dos triángulos unidos por una arista) y `petersen` no tienen ciclo hamiltoniano. En `twoTriangles` la v1 lo prueba: los vértices de grado 2 fuerzan cada triángulo a ser un ciclo de 3. En `petersen` todos los vértices tienen grado 3, así que nada queda forzado: la v1 responde `false` solo después de que la reparación completa se queda sin movimientos.
- `k4` se encuentra de inmediato.

## El diseño original y qué conservó la v1

El primer diseño recorría la rama A por niveles y, en cada vértice `cur`, buscaba aristas cruzadas hacia la rama B en el mismo nivel o en el superior. Guardaba `({before, cur, after}, nivel)` y subía por B desde el destino `x`:

| Caso | Al subir por B se encuentra… | Resultado | En la v1 |
| --- | --- | --- | --- |
| 1 | La raíz, y `cur` es el final de la línea | Se agrega el tramo de B al final | `takeUnder` / `hangUnder` (sin regla de niveles) |
| 2 | Un vértice `y` vecino de `after` | Se inserta `x … y` entre `cur` y `after` | `takeBetween` con el hijo de `v` |
| 3 | Un vértice `y` vecino de `before` | Se inserta `y … x` entre `before` y `cur` | `takeBetween` con el padre de `v` |
| 4 | Nada | Se deja un **pin** en ese nivel para retomarlo después | No implementado |

| Regla del diseño | En la v1 |
| --- | --- |
| Reescanear los niveles insertados tras cada inserción | Tras insertar arriba de `v`, el recorrido vuelve al padre y pasa por el tramo |
| Vértices huérfanos: el extremo de la línea baja por una arista del árbol | Los huérfanos quedan como piezas sueltas y se **dan** (`give`) |
| Mirar un nivel abajo / revisar en ambas direcciones | No hace falta: las tomas usan cualquier arista cruzada, sin importar el nivel |
| Se guardan todos los padres de cada vértice | Un padre por vértice; los demás son aristas cruzadas |
| Reemplazos internos (rotaciones de Pósa) | `rotateUnder` durante el recorrido, la búsqueda de rotaciones al final, y los movimientos de dos aristas de la reparación (`flip`, `swapTails`) |
| Varias ramas caben en el mismo hueco: puntos de elección con retroceso | No implementado: la v1 es voraz y aplica el primer movimiento que cabe |
| Terminación: las piezas solo entran a la línea; una rotación por extremo nuevo | Tope de `n` pasadas, `n` vueltas de extensión, y cada par de extremos se prueba una vez |
| Poda: subárbol con menos de 2 aristas hacia el resto, nivel con un solo vértice | No como en el diseño. La reparación prueba el "no" con las aristas que fuerzan los vértices de grado 2 |
| Raíz = vértice de menor grado | La raíz la elige quien llama; el benchmark usa 0. Medido: la raíz de **mayor** grado funciona mejor |

## Limitaciones y problemas

Observados en la v1:

1. **Solo a veces puede decir "no".** `false` significa "no se encontró". Las aristas forzadas por los vértices de grado 2 prueban la mayoría de los "no" en grafos dispersos (el 95 % de los grafos aleatorios chicos sin ciclo, `twoTriangles`), pero no en grafos sin vértices de grado 2 (`petersen`). Esos corren la reparación completa antes de responder, que es el caso más lento: hasta cerca de 1.5 s con 30 a 40 vértices.
2. **Voraz y sin memoria.** Cada paso aplica el primer movimiento que cabe y nunca vuelve a los demás. Las ramas pueden pasarse un tramo de un lado a otro (el [tira y afloja](#tira-y-afloja)), y lo único que las detiene es el tope de pasadas. Es la pregunta abierta del diseño, "dar o tomar: qué rama se queda con la línea", apareciendo en la práctica.
3. **La línea puede fijar las aristas equivocadas.** Una rotación cambia una arista. Cuando la línea usa dos o más aristas que el ciclo no usa (como en `tugOfWar`), ninguna cadena de rotaciones simples la cierra. Los movimientos de dos aristas de la reparación arreglaron todos los casos vistos hasta ahora, pero prueban un movimiento por línea: una línea que necesite dos movimientos seguidos lejos de las rotaciones seguiría fallando.
4. **Dependía de la raíz.** Solo tomar, dar y rotar no encuentran el ciclo desde alguna raíz en cerca del 1 % de los grafos hamiltonianos chicos (17 a 29 de unos 2550 por semilla), sobre todo con raíces de grado bajo. Con la reparación, la v1 encontró el ciclo desde **todas** las raíces de 25 480 grafos hamiltonianos (n = 5–20, 10 semillas). La meta sigue siendo que la raíz no importe, así que esto es lo que hay que volver a revisar después de cada cambio (`TestV1EveryRoot`).
5. **Depende del primer padre y del orden de los vecinos.** El árbol guarda un padre por vértice, y en grafos de lista el orden de los mapas de Go cambia cuál es. El mismo grafo con la misma raíz puede fallar o funcionar entre corridas.
6. **Punto difícil: grafos dispersos.** Los grafos con 1.2 a 1.4 aristas por vértice son los que más fallan, y los vértices que faltan suelen ser cadenas de vértices de grado 2 que tocan la línea solo en sus dos extremos.
7. **Costo fijo.** En grafos chicos gana fuerza bruta: el BFS, el recorrido y las copias que hace la búsqueda de rotaciones cuestan decenas de microsegundos, mientras que el primer camino de fuerza bruta suele funcionar en cerca de un microsegundo. En grafos sin ciclo que no se pueden probar, dominan las copias de la reparación.

## Resultados

Corridas del benchmark con la reparación (raíz 0, analizadas con duckdb; se regeneran con la misma `-seed`):

| Conjunto | Generador | Grafos hamiltonianos | La v1 encontró | Ciclos afirmados que no existen | Mediana v1 | Mediana fuerza bruta | Mediana Held–Karp |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `v1Default` (`-seed 1 -graphs 3000`, n = 8–14) | `hamiltonian` | 1521 | 1521 (100 %) | 0 | 11.5 µs | 0.4 µs | 25.6 µs |
| | `random` | 1295 | 1295 (100 %) | 0 | 14.4 µs | 0.5 µs | 19.9 µs |
| `v1Sparse` (`-seed 2 -graphs 2000 -vert-range 15-26 -density 0.05-0.2`) | `hamiltonian` | 1027 | 1027 (100 %) | 0 | 17.9 µs | 1.1 µs | — |
| | `random` | 691 | 691 (100 %) | 0 | 43.9 µs | 1.8 µs | — |

`devScaling` (`-seed 42 -graphs 150 -vert-range 20-40 -density 0.05-0.15`): 109 de 109 ciclos, sin afirmaciones falsas. Un grafo de 40 vértices sin ciclo le toma 1.4 s a la v1 (fuerza bruta: 167 s).

Antes de la reparación (`-vert-range 8-24 -density 0.1-0.35 -graphs 3000`, sin semilla): 1501 de 1502 y 1209 de 1211.

Qué paso terminó el trabajo antes de la reparación (medición instrumentada de una sola vez, grafos hamiltonianos con n = 5–30, raíz aleatoria):

| Lo terminó | Porcentaje |
| --- | --- |
| Solo tomar y dar | 62 % |
| Búsqueda de cierre (todo ya estaba en la línea) | 15 % |
| Extensión, y luego cierre | 23 % |
| No se encontró | 0.4 % |

## Siguientes pasos

- Recordar los movimientos dentro de una pasada para que un tramo no vuelva de donde vino, o decidir qué rama se lo queda.
- Puntos de elección y retroceso sobre las tomas, como en el diseño, para que "no se encontró" pase a ser una respuesta real.
- Más reglas de poda del diseño, para probar el "no" en grafos sin vértices de grado 2 (`petersen`).
- Una reparación más barata: deshacer movimientos en vez de copiar el árbol, para que los grafos sin ciclo que no se pueden probar no paguen cada copia.
- Usar las aristas forzadas también durante el recorrido, no solo como prueba: las fallas vistas empezaron con el recorrido tomando una arista que un vértice de grado 2 descartaba.
