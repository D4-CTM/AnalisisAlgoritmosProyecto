package branchpruner

import (
	"backend/lib/structures/graphs/graph"
	"context"
)

// FinalV1 with its instrumentation on, for benchmarks: with BRANCH_PRUNE_STATS set it prints what it did to stderr
// when it returns (see runStats), and with BRANCH_PRUNE_TRACE set each step as it reaches it (see trace). Same
// answers as FinalV1. The counters are shared by the package, so don't run it concurrently
// Function created by claude
func DebugV1(ctx context.Context, g graph.Graph, root uint32, errorOnDisjointed bool) (found bool, err error) {
	statsOn, traceOn = statsEnv, traceEnv
	defer func() { statsOn, traceOn = false, false }()

	if statsOn {
		stats = runStats{Vertices: g.Vertices(), Edges: g.Edges(), Root: root, Phase: "prune",
			MoveTries: map[string]int{}, MoveDone: map[string]int{}}
		curMove = nil
		defer func() { printStats(found, err) }()
	}

	return FinalV1(ctx, g, root, errorOnDisjointed)
}
