package branchpruner

import (
	"backend/lib/solvers"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

// Every version takes (g graph.Graph, root uint32, errorOnDisjointed bool).
var versions = map[string]solvers.SolverFunc{
	"v1": func(ctx context.Context, args ...any) (bool, error) {
		g, err := solvers.Arg[graph.Graph](args, 0)
		if err != nil {
			return false, err
		}

		root, err := solvers.Arg[uint32](args, 1)
		if err != nil {
			return false, err
		}

		errorOnDisjointed, err := solvers.Arg[bool](args, 2)
		if err != nil {
			return false, err
		}

		return V1(ctx, g, root, errorOnDisjointed)
	},
}

// Returns the solver for `version`. An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (solvers.SolverFunc, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := versions[version]
	if !ok {
		return nil, fmt.Errorf("Invalid solver version %q. Expected: v1", version)
	}

	return solve, nil
}
