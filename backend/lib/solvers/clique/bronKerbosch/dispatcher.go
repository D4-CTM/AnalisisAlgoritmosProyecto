package bronkerbosch

import (
	"backend/lib/solvers"
	"backend/lib/solvers/clique"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

// Every version takes `(g graph.Graph, k uint32)` and an optional `out *[]uint32`
// filled with the `k` vertex indices when a clique is found.
var versions = map[string]solvers.SolverFunc{
	"v1": clique.GraphAndK(SolverV1),
	"v2": clique.GraphAndK(SolverV2),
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
