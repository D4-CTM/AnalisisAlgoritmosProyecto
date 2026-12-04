package bruteforce

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
	"time"
)

// Reports whether a graph has a Hamiltonian cycle and how long the search took.
type BruteForceFunc func(graph.Graph) (bool, time.Duration, error)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v2"

var solvers = map[string]BruteForceFunc{
	"v1": SolverV1,
	"v2": SolverV2,
}

// Returns the solver for `version` ("v1" or "v2"). An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (BruteForceFunc, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := solvers[version]
	if !ok {
		return nil, fmt.Errorf("Invalid solver version %q. Expected: v1 or v2", version)
	}

	return solve, nil
}
