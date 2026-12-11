// Package branchingsolver is the final Hamiltonian cycle solver: it composes the other line-based solvers into one
// pipeline on a single pathcover.State. Start at solver.go. Every stage comes from the package that owns it:
//   - ../reductions/core: forced edges, the cut proofs and the split at a 2-vertex cut;
//   - ../pathCover/core: the State, the stage loop, the starting line, the cheap moves and the restarts;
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
// answer and the cycle. The bool is true only for Found.
var versions = map[string]solvers.SolverFunc{
	"v1":      pathcover.WithOutcome(SolverV1),
	"v2":      pathcover.WithOutcome(SolverV2),
	"compact": pathcover.WithOutcome(SolverCompact),
}

// Returns the solver for `version` ("v1", "v2" or "compact"). An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (solvers.SolverFunc, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := versions[version]
	if !ok {
		return nil, fmt.Errorf("invalid solver version %q, expected: v1, v2 or compact", version)
	}

	return solve, nil
}
