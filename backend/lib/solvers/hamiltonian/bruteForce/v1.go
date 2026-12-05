package bruteforce

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
)

type _VisitorNode struct {
	idx     uint32
	visited uint32
}

// Original solver: generic backtracking over the Graph interface, kept for comparison with SolverV2.
func SolverV1(ctx context.Context, g graph.Graph) (bool, error) {
	var nodeA uint32 = 0
	verts := g.Vertices()

	if nodeA == verts-1 {
		return false, fmt.Errorf("Single node graph")
	}

	if verts < 3 {
		return false, fmt.Errorf("Hamiltonian cycle graph's require at least 3 nodes")
	}

	vA := _VisitorNode{
		idx:     nodeA,
		visited: 1,
	}

	vB := _VisitorNode{
		idx:     0,
		visited: 0,
	}

	visited := make([]bool, verts)
	visited[vA.idx] = true

	return solver(ctx, &vA, &vB, visited, g, verts)
}

func solver(ctx context.Context, head, tail *_VisitorNode, visitMap []bool, g graph.Graph, verts uint32) (bool, error) {
	if (head.visited + tail.visited) == verts {
		return g.HasNeighboor(head.idx, tail.idx), nil
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}
	from := head.idx
	neighboors, _, err := g.UnweightedNeighboors(from, 1)

	if err != nil {
		return false, err
	}

	for idx := range neighboors {
		if visitMap[idx] {
			continue
		}

		visitMap[idx] = true
		head.idx = idx
		head.visited += 1

		if ok, err := solver(ctx, tail, head, visitMap, g, verts); err != nil || ok {
			return ok, err
		}

		visitMap[idx] = false
		head.visited -= 1
		head.idx = from
	}

	return false, nil
}
