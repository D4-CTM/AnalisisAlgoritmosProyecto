package branchshift

import (
	"backend/lib/structures/graphs/graph"
	"context"
)

// V8 is the simplified branch shift, and the only version with no exact search in it: everything runs in polynomial
// time. It deletes the edges no cycle can use (see propagate), splits at cuts (see splitAt), builds a Warnsdorff tree
// (see dfs.RunWarnsdorff), and merges its branches as free lines until one closes (see pStage). It is V6 without
// closeSeam's window. `true` always comes with a Hamiltonian cycle; `false` means "not found", except on a
// disconnected graph, one with a cut vertex, one with a 2-vertex cut with 3 or more sides, or one where the forcing meets
// a contradiction, which have none.
// Fails if a vertex has 1 edge or fewer.
// Function created by claude
func V8(ctx context.Context, g graph.Graph) (bool, error) {
	return run(ctx, g, options{splits: true, warnsdorff: true, lines: true, propagate: true})
}
