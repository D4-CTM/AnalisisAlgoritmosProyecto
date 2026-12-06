package decoders

import (
	"backend/lib/structures/graphs/graph"
	"bytes"
	"fmt"
	"io"
	"math"
)

// Decodes one graph in Brendan McKay's graph6 format (as used by House of Graphs and nauty) into a graph of `kind`.
//
// The input is a single line, optionally prefixed by `>>graph6<<`. Every byte holds 6 bits plus 63. The first
// bytes give the vertex count `n`, then the upper triangle follows column by column: (0,1), (0,2), (1,2), (0,3)…
// Files with one graph per line must be split by the caller.
// Function created by claude
func Graph6(r io.Reader, kind graph.GraphType) (graph.Graph, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	data := bytes.TrimPrefix(bytes.TrimSpace(raw), []byte(">>graph6<<"))
	if bytes.ContainsAny(data, "\r\n") {
		return nil, fmt.Errorf("The graph6 input holds more than one graph. Expected: a single line")
	}
	if len(data) > 0 && data[0] == ':' {
		return nil, fmt.Errorf("The input is sparse6. Expected: graph6")
	}
	for _, c := range data {
		if c < 63 || c > 126 {
			return nil, fmt.Errorf("Invalid graph6 byte %q. Expected: a byte in [63, 126]", c)
		}
	}

	n, data, err := graph6Vertices(data)
	if err != nil {
		return nil, err
	}

	pairs := n * (n - 1) / 2
	if want := (pairs + 5) / 6; uint64(len(data)) != want {
		return nil, fmt.Errorf("The graph6 edge data has %d bytes, expected %d for %d vertices", len(data), want, n)
	}

	g, err := graph.NewEmpty(uint32(n), kind)
	if err != nil {
		return nil, err
	}

	var k uint64
	for j := uint64(1); j < n; j++ {
		for i := range j {
			if (data[k/6]-63)&(1<<(5-k%6)) != 0 {
				if err := addEdge(g, i, j); err != nil {
					return nil, err
				}
			}
			k++
		}
	}

	return g, nil
}

// Reads the graph6 vertex count at the start of `data` and returns it with the rest of `data`.
// `n` takes 1 byte when below 63, `~` plus 3 bytes when below 2^18, and `~~` plus 6 bytes otherwise.
// Function created by claude
func graph6Vertices(data []byte) (uint64, []byte, error) {
	size := 1
	switch {
	case len(data) == 0:
		return 0, nil, fmt.Errorf("The graph6 input is empty")
	case data[0] != 126:
		return uint64(data[0] - 63), data[1:], nil
	case len(data) > 1 && data[1] == 126:
		data, size = data[2:], 6
	default:
		data, size = data[1:], 3
	}

	if len(data) < size {
		return 0, nil, fmt.Errorf("The graph6 vertex count is cut short")
	}

	var n uint64
	for _, c := range data[:size] {
		n = n<<6 | uint64(c-63)
	}
	if n > math.MaxUint32 {
		return 0, nil, fmt.Errorf("The graph6 input has %d vertices, at most %d are supported", n, uint64(math.MaxUint32))
	}

	return n, data[size:], nil
}
