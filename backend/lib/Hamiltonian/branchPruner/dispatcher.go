package branchpruner

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"time"
)

// Reports whether a graph has a Hamiltonian cycle and how long the search took.
type BranchPruneSolver func(g graph.Graph, root uint32, errorOnDisjointed bool) (bool, time.Duration, error)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

var solvers = map[string]BranchPruneSolver{
	"v1": V1,
}

// Returns the solver for `version`. An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (BranchPruneSolver, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := solvers[version]
	if !ok {
		return nil, fmt.Errorf("Invalid solver version %q. Expected: v1", version)
	}

	return solve, nil
}
