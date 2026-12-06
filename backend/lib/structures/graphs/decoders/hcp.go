package decoders

import (
	"backend/lib/structures/graphs/graph"
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Decodes a TSPLIB HCP file (as used by TSPLIB's `alb*.hcp` and the FHCP Challenge Set) into a graph of `kind`.
//
// The header is `KEY : VALUE` lines; only `TYPE` (must be HCP), `DIMENSION` (the vertex count) and
// `EDGE_DATA_FORMAT` (must be EDGE_LIST, its default) are read. `EDGE_DATA_SECTION` is followed by
// one edge per line, as two 1-based vertices, and ends at `-1`, `EOF` or the end of the input.
// Vertices are shifted to 0-based.
// Function created by claude
func Hcp(r io.Reader, kind graph.GraphType) (graph.Graph, error) {
	sc := bufio.NewScanner(r)

	var dim uint64
	inSection := false
	for !inSection && sc.Scan() {
		key, value, _ := strings.Cut(sc.Text(), ":")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)

		switch key {
		case "TYPE":
			if value != "HCP" {
				return nil, fmt.Errorf("Invalid HCP TYPE %q. Expected: HCP", value)
			}
		case "DIMENSION":
			n, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				return nil, fmt.Errorf("Invalid HCP DIMENSION %q. Expected: a vertex count", value)
			}
			dim = n
		case "EDGE_DATA_FORMAT":
			if value != "EDGE_LIST" {
				return nil, fmt.Errorf("Invalid HCP EDGE_DATA_FORMAT %q. Expected: EDGE_LIST", value)
			}
		case "EDGE_DATA_SECTION":
			inSection = true
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if !inSection {
		return nil, fmt.Errorf("The HCP input has no EDGE_DATA_SECTION")
	}
	if dim == 0 {
		return nil, fmt.Errorf("The HCP input needs a DIMENSION above 0 before EDGE_DATA_SECTION")
	}

	g, err := graph.NewEmpty(uint32(dim), kind)
	if err != nil {
		return nil, err
	}

	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "-1" || fields[0] == "EOF" {
			break
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("Invalid HCP edge %q. Expected: two vertices per line", sc.Text())
		}

		a, errA := strconv.ParseUint(fields[0], 10, 64)
		b, errB := strconv.ParseUint(fields[1], 10, 64)
		if errA != nil || errB != nil || a == 0 || b == 0 {
			return nil, fmt.Errorf("Invalid HCP edge %q. Expected: two vertices in [1, %d]", sc.Text(), dim)
		}

		if err := addEdge(g, a-1, b-1); err != nil {
			return nil, err
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	return g, nil
}
