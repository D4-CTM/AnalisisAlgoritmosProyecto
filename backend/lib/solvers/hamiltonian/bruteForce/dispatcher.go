package bruteforce

import (
	"backend/lib/solvers"
	"backend/lib/solvers/hamiltonian"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v2"

// Every version takes a single argument: the graph.Graph to search.
var versions = map[string]solvers.SolverFunc{
	"v1": hamiltonian.GraphOnly(SolverV1),
	"v2": hamiltonian.GraphOnly(SolverV2),
}

// Returns the solver for `version` ("v1" or "v2"). An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (solvers.SolverFunc, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := versions[version]
	if !ok {
		return nil, fmt.Errorf("Invalid solver version %q. Expected: v1 or v2", version)
	}

	return solve, nil
}
