# 4. Pósa (`posa/core/posa.go`)

La línea base de la comunidad: extensión y rotación con elecciones al azar (Pósa, 1976). Nunca prueba que no hay
ciclo. Ya usa el `State` ([01-State.md](01-State.md)), pero con una sola línea y piezas de un vértice.

## Idea

Se tiene un camino. Si su cola tiene un vecino fuera del camino, se agrega (extensión). Si no, la cola toca algún
vértice `Line[i]` del camino: invertir `Line[i+1..último]` mantiene todos los vértices y deja a `Line[i+1]` como cola
nueva (rotación). La cola nueva puede tener vecinos libres, y se sigue.

```
antes:   L0 … Li  Li+1 … Lk      (Lk toca a Li)
después: L0 … Li  Lk … Li+1      (Li+1 es la cola nueva)
```

## Código

```go
start := uint32(s.Rand.IntN(s.N))
s.AppendLine(s.CutStretch(s.PieceOf[start], 0, 0))

for step := 0; step < STEP_FACTOR*s.N*s.N && !s.CloseIfDone(); step++ {
	// ... ctx cada 2^16 pasos
	if !Extend(s) {
		Rotate(s)
	}
}
```

- **`Extend`:** agrega a la cola un vecino libre elegido al azar.
- **`Rotate`:** elige al azar un pivote `Line[i]` vecino de la cola, con i < último − 1, e invierte el tramo.
- **`randomNeighbour`:** escoge uniforme sin armar lista (muestreo de reservorio de tamaño 1): el k-ésimo candidato
  reemplaza al elegido con probabilidad 1/k.

```go
seen++
if s.Rand.IntN(seen) == 0 {
	picked = u
}
```

- **`STEP_FACTOR = 10`:** corta a los 10·n² pasos, para que un grafo que no cierra se rinda (`NotFound`) en vez de
  correr hasta el timeout.

## Costo

| Caso | Cota | Por qué |
| --- | --- | --- |
| Peor | O(n³) | 10·n² pasos; cada uno recorre los vecinos de la cola, O(n/w + Δ), o invierte un tramo, O(n) |
| Mejor | Θ(n²/w + m) | armar el `State`; luego n extensiones seguidas y cierra |

## Qué le falta (y lo toma el path cover)

- Empieza en un vértice al azar y elige al azar: no aprovecha la estructura del grafo.
- Solo crece por la cola y solo tiene un camino: los vértices que no alcanza no se juntan en nada.
- Nunca dice "no hay ciclo".
