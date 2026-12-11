// Package branchingsolver is the final Hamiltonian cycle solver: a list of stages that reduce the graph, build one line
// through it and repair that line, all working on one pathcover.State. Start at v1.go, then core.Solve. The pieces:
//   - core: Solve, its configuration and every stage;
//   - utilities: what the stages compute on demand, such as the exact window searches, DFS lowpoints and BFS chains;
//   - ../share: the State, its line and piece helpers and the Outcome, shared with the Pósa baseline.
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
	"v1": pathcover.WithOutcome(SolverV1),
}

// Returns the solver for `version` ("v1"). An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (solvers.SolverFunc, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := versions[version]
	if !ok {
		return nil, fmt.Errorf("invalid solver version %q, expected: v1", version)
	}

	return solve, nil
}
