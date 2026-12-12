// Package branchingsolver is the final Hamiltonian cycle solver: it composes the other line-based solvers into one
// pipeline on a single pathcover.State. Start at v1.go. Every stage comes from the package that owns it:
//   - ../reductions/core: forced edges;
//   - ../pathCover/core: the State, the starting line, the cheap moves and Restart;
//   - ../windows/core: the exact searches on windows of the line.
package branchingsolver

import (
	"backend/lib/solvers"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

// Every version takes the graph.Graph to search and, optionally, a *pathcover.Outcome that receives the three-valued
// answer and the cycle and, after it, an int: how many restarts the build may make (default RESTARTS). The bool is
// true only for Found.
var versions = map[string]solvers.SolverFunc{
	"v1":       pathcover.WithRestarts(SolverV1, RESTARTS),
	"debug_v1": pathcover.WithRestarts(DebugV1, RESTARTS),
	"dfs":      pathcover.WithRestarts(SolverDfs, RESTARTS),
	"notree":   pathcover.WithRestarts(SolverNoTree, RESTARTS),
}

// Returns the solver for `version` ("v1", "debug_v1", "dfs" or "notree"). An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (solvers.SolverFunc, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := versions[version]
	if !ok {
		return nil, fmt.Errorf("Invalid solver version %q. Expected: v1, debug_v1, dfs or notree", version)
	}

	return solve, nil
}
