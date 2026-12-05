# Branch & Prune: la idea

El concepto central del solver de ciclo hamiltoniano *branch & prune*, qué hace la v1 con él y dónde se queda corta. [English](BranchPruneIdea.md). Función por función: [BranchPruneImplementation.md](BranchPruneImplementation.md). Conceptos base (Dirac, Chvátal, rotaciones de Pósa): [HamiltonianCycle.md](HamiltonianCycle.md).

## En un párrafo

Se arma un árbol BFS desde una raíz. Un ciclo hamiltoniano cortado en la raíz es una sola línea, y en el árbol aparece como dos ramas que bajan desde la raíz y se encuentran abajo. El solver intenta convertir el árbol en esa línea repitiendo tres pasos:

1. **Tomar** tramos de otras ramas.
2. **Dar** a otras ramas los vértices que una toma dejó sueltos.
3. **Rotar** (Pósa) cuando no queda otra opción.

Termina cuando el árbol es una sola línea que pasa por todos los vértices y cuyos extremos son vecinos: ese es el ciclo.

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
rotar hasta que los extremos sean vecinos ─► ciclo, o "no se encontró"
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

`tugOfWar` (12 vértices, todos con 2 o 3 aristas) es hamiltoniano, y la v1 no lo encuentra desde la raíz 0.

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

Desde ahí, cada pasada hace los mismos dos movimientos: la hoja 5 toma el tramo `1 … 11`, y luego la hoja 10 lo recupera. Cada pasada informa un movimiento, así que el ciclo corre las 12 pasadas y termina donde empezó. La línea final es `5-3-0-4-2-10-1-9-6-8-7-11`; sus extremos 5 y 11 no son vecinos, y ninguna cadena de rotaciones los vuelve vecinos. Un ciclo real es `0-3-5-1-10-2-4-7-11-9-6-8-0`: la línea usa las aristas `1-9` y `8-7`, donde el ciclo necesita `5-1`, `4-7`, `11-9` y `8-0`. Desde cualquier raíz que no sea 0 u 8, la v1 lo encuentra.

### Sin ciclo: `twoTriangles`, `petersen`, `k4`

- `twoTriangles` (dos triángulos unidos por una arista) y `petersen` no tienen ciclo hamiltoniano. La v1 responde `false`, pero solo porque se quedó sin movimientos; no tiene forma de probarlo.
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
| Reemplazos internos (rotaciones de Pósa) | `rotateUnder` durante el recorrido, y la búsqueda de rotaciones al final |
| Varias ramas caben en el mismo hueco: puntos de elección con retroceso | No implementado: la v1 es voraz y aplica el primer movimiento que cabe |
| Terminación: las piezas solo entran a la línea; una rotación por extremo nuevo | Tope de `n` pasadas, `n` vueltas de extensión, y cada par de extremos se prueba una vez |
| Poda: subárbol con menos de 2 aristas hacia el resto, nivel con un solo vértice | No implementada |
| Raíz = vértice de menor grado | La raíz la elige quien llama; el benchmark usa 0. Medido: la raíz de **mayor** grado funciona mejor |

## Limitaciones y problemas

Observados en la v1:

1. **No puede decir "no".** `false` significa "no se encontró". Sin la poda y el retroceso del diseño, no hay prueba de que un grafo no tenga ciclo (`petersen`, `twoTriangles`).
2. **Voraz y sin memoria.** Cada paso aplica el primer movimiento que cabe y nunca vuelve a los demás. Las ramas pueden pasarse un tramo de un lado a otro (el [tira y afloja](#tira-y-afloja)), y lo único que las detiene es el tope de pasadas. Es la pregunta abierta del diseño, "dar o tomar: qué rama se queda con la línea", apareciendo en la práctica.
3. **La línea puede fijar las aristas equivocadas.** Una rotación cambia una arista. Cuando la línea usa dos o más aristas que el ciclo no usa (como en `tugOfWar`), ninguna cadena de rotaciones simples la cierra.
4. **Depende de la raíz.** Toda falla vista hasta ahora se resolvió desde otras raíces. Las raíces de grado bajo fallan más: según el grado de la raíz, fallaron el 16 % de las corridas con grado 2, el 8 % con 3, el 6 % con 4, el 3 % con 5 y ninguna con 6 o más (n = 5–84, raíz aleatoria). Reintentar desde las raíces de mayor grado encontró todos los ciclos de 3600 grafos de prueba con a lo más 7 raíces, pero la v1 prueba una sola raíz.
5. **Depende del primer padre y del orden de los vecinos.** El árbol guarda un padre por vértice, y en grafos de lista el orden de los mapas de Go cambia cuál es. El mismo grafo con la misma raíz puede fallar o funcionar entre corridas.
6. **Punto difícil: grafos dispersos.** Los grafos con 1.2 a 1.4 aristas por vértice son los que más fallan, y los vértices que faltan suelen ser cadenas de vértices de grado 2 que tocan la línea solo en sus dos extremos.
7. **Costo fijo.** En grafos chicos gana fuerza bruta: el BFS, el recorrido y las copias que hace la búsqueda de rotaciones cuestan decenas de microsegundos, mientras que el primer camino de fuerza bruta suele funcionar en cerca de un microsegundo.

## Resultados

Corrida del benchmark (`-vert-range 8-24 -density 0.1-0.35 -graphs 3000`, raíz 0, analizada con duckdb):

| Generador | Grafos hamiltonianos | La v1 encontró | Ciclos afirmados que no existen | Mediana v1 | Mediana fuerza bruta | Mediana Held–Karp |
| --- | --- | --- | --- | --- | --- | --- |
| `hamiltonian` | 1502 | 1501 (99.93 %) | 0 | 27 µs | 1.3 µs | 950 µs |
| `random` | 1211 | 1209 (99.83 %) | 0 | 37 µs | 2.2 µs | 1.2 ms |

Qué paso terminó el trabajo (medición instrumentada de una sola vez, grafos hamiltonianos con n = 5–30, raíz aleatoria):

| Lo terminó | Porcentaje |
| --- | --- |
| Solo tomar y dar | 62 % |
| Búsqueda de cierre (todo ya estaba en la línea) | 15 % |
| Extensión, y luego cierre | 23 % |
| No se encontró | 0.4 % |

## Siguientes pasos

- Recordar los movimientos dentro de una pasada para que un tramo no vuelva de donde vino, o decidir qué rama se lo queda.
- Puntos de elección y retroceso sobre las tomas, como en el diseño, para que "no se encontró" pase a ser una respuesta real.
- Las reglas de poda del diseño, para probar el "no" de forma barata.
- Un movimiento más fuerte que una rotación (cambiar dos aristas a la vez, o deshacer una colocación anterior).
- Elección de raíz: primero la de mayor grado, luego reintentos.
