// Package reductions is the reductions solver: forced-edge propagation, the cut-vertex and 2-vertex-cut checks, and the split at a
// 2-vertex cut, with nothing built. It finds a cycle only when the forced edges form one.
// The algorithm lives in core; this package only exposes it as a solver.
package reductions

import (
	"backend/lib/solvers"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

// Every version takes the graph.Graph to search and, optionally, a *pathcover.Outcome that receives the answer and the
// cycle. The bool is true only when a cycle was found.
var versions = map[string]solvers.SolverFunc{
	"v1": pathcover.WithOutcome(SolverV1),
}

// Returns the solver for `version` ("v1"). An empty string selects DEFAULT_VERSION.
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
