package branchshift

import (
	"backend/lib/solvers"
	"backend/lib/solvers/hamiltonian"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

// Every version takes a single argument: the graph.Graph to search. The line always starts at vertex 0.
// "debug_v1" is v1 with the stats of BRANCH_SHIFT_STATS (DebugV1), for benchmarks.
var versions = map[string]solvers.SolverFunc{
	"v1":       hamiltonian.GraphOnly(V1),
	"debug_v1": hamiltonian.GraphOnly(DebugV1),
}

// Returns the solver for `version`. An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (solvers.SolverFunc, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := versions[version]
	if !ok {
		return nil, fmt.Errorf("Invalid solver version %q. Expected: v1 or debug_v1", version)
	}

	return solve, nil
}
