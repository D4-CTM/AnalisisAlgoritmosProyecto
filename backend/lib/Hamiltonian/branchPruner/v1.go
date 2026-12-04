package branchpruner

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/graph"
	"time"
)

func branchPruner(b *bfs.BfsTree) error {
	_ = b

	return nil
}

func V1(g graph.Graph, root uint32, errorOnDisjointed bool) (bool, time.Duration, error) {
	var b, err = bfs.CreateBfsTree(g, root, 1, errorOnDisjointed)
	if err != nil {
		return false, 0, err
	}

	now := time.Now()
	err = branchPruner(b)
	dur := time.Since(now)

	if err != nil {
		return false, 0, err
	}

	return false, dur, nil
}
