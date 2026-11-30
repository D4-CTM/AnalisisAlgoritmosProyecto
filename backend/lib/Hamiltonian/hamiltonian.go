package hamiltonian

import (
	"backend/lib/graph"
	"fmt"
	"time"
)

type _VisitorNode struct {
	idx     uint32
	visited uint32
}

func Solver(g graph.Graph) (bool, time.Duration, error) {
	var nodeA uint32 = 0
	verts := g.Vertices()

	if nodeA == verts {
		return false, 0, fmt.Errorf("Single node graph")
	}

	if verts < 3 {
		return false, 0, fmt.Errorf("Hamiltonian cycle graph's require at least 3 nodes")
	}

	vA := _VisitorNode{
		idx:     nodeA,
		visited: 1,
	}

	visited := make([]bool, verts)
	visited[nodeA] = true
	beg := time.Now()
	solved, err := solver(&vA, visited, g, verts)
	end := time.Now()

	if err != nil {
		return false, 0, err
	}

	dur := beg.Sub(end)
	return solved, dur, err
}

func solver(head *_VisitorNode, visitMap []bool, g graph.Graph, verts uint32) (bool, error) {
	if head.visited == verts {
		return g.HasNeighboor(head.idx, 0), nil
	}
	from := head.idx
	neighboors, err := g.Neighboors(from)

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

		if ok, err := solver(head, visitMap, g, verts); err != nil || ok {
			return ok, err
		}

		visitMap[idx] = false
		head.visited -= 1
		head.idx = from
	}
	return false, nil
}
