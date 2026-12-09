package branchshift

import (
	"backend/lib/structures/graphs/graph"
	"context"
)

// V4 is V3 on a Warnsdorff DFS tree (see dfs.RunWarnsdorff): the DFS always goes on to the unvisited neighbour with the
// fewest unvisited neighbours, so the line starts longer, for it and for every piece a split leaves.
// `false` means "not found", except on a disconnected graph, one with a cut vertex, or one with a 2-vertex cut with
// 3 or more sides, which have none.
// Fails if a vertex has 1 edge or fewer.
// Function created by claude
func V4(ctx context.Context, g graph.Graph) (bool, error) {
	return run(ctx, g, options{windows: true, splits: true, warnsdorff: true})
}
