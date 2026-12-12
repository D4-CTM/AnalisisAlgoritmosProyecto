// Package pathcover is the path-cover solver: a BFS starting line and pieces, grown by Pósa extension and rotation,
// and segment insertion.
// The algorithm lives in core; this package only exposes it as a solver.
package pathcover

import (
	"backend/lib/solvers"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

// Every version takes the graph.Graph to search and, optionally, a *pathcover.Outcome that receives the answer and the
// cycle. v2 also takes, optionally and after the Outcome, an int: how many restarts it may make (default RESTARTS).
// The bool is true only when a cycle was found.
var versions = map[string]solvers.SolverFunc{
	"v1": pathcover.WithOutcome(SolverV1),
	"v2": pathcover.WithRestarts(SolverV2, RESTARTS),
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
