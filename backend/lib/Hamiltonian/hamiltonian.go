package hamiltonian

import (
	"backend/lib/graph"
	"fmt"
)

type _VisitorNode struct {
	idx     uint32
	visited uint32
}

func Solver(g graph.Graph) (bool, error) {
	var nodeA uint32 = 0
	nodeB := g.Vertices() - 1

	if nodeA == nodeB {
		return false, fmt.Errorf("Single node graph")
	}

	if nodeB < 3 {
		return false, fmt.Errorf("Hamiltonian cycle graph's require at least 3 nodes")
	}

	vA := _VisitorNode{
		idx:     nodeA,
		visited: 1,
	}

	vB := _VisitorNode{
		idx:     nodeB,
		visited: 1,
	}

	visitMap := map[uint32]bool{}
	return solver(&vA, &vB, &visitMap, g, nodeB + 1)
}

func solver(nodeA, nodeB *_VisitorNode, visitMap *map[uint32]bool, g graph.Graph, verts uint32) (bool, error) {
	initIdx := nodeA.idx
	neihboors, err := g.Neighboors(initIdx)
	if err != nil {
		return false, err
	}

	(*visitMap)[nodeA.idx] = true
	isAlone := true

	for idx := range neihboors {
		if (*visitMap)[idx] {
			if nodeA.visited + nodeB.visited == verts {
				return true, nil
			}
			continue
		}

		(*visitMap)[idx] = true
		nodeA.visited += 1
		nodeA.idx = idx
		solved, err := solver(nodeB, nodeA, visitMap, g, verts)
		if err != nil {
			return false, err
		}

		if solved {
			return true, nil
		}

		(*visitMap)[idx] = false
		nodeA.visited -= 1
	}

	if isAlone {
		return false, fmt.Errorf("Node %d only has 1 edge", nodeA.idx)
	}

	(*visitMap)[initIdx] = false
	nodeA.idx = initIdx
	nodeA.visited -= 1

	return false, nil
}
