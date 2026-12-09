package branchshift

import (
	"backend/lib/solvers"
	"backend/lib/solvers/hamiltonian"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

// Every version takes a single argument: the graph.Graph to search. The line always starts at vertex 0.
// "debug_v1" to "debug_v8" are v1 to v8 with the stats of BRANCH_SHIFT_STATS (DebugV1 … DebugV6, DebugV8), for
// benchmarks. There is no v7: it was dropped (see docs/BranchShiftExperiments.md).
var versions = map[string]solvers.SolverFunc{
	"v1":       hamiltonian.GraphOnly(V1),
	"v2":       hamiltonian.GraphOnly(V2),
	"v3":       hamiltonian.GraphOnly(V3),
	"v4":       hamiltonian.GraphOnly(V4),
	"v5":       hamiltonian.GraphOnly(V5),
	"v6":       hamiltonian.GraphOnly(V6),
	"v8":       hamiltonian.GraphOnly(V8),
	"debug_v1": hamiltonian.GraphOnly(DebugV1),
	"debug_v2": hamiltonian.GraphOnly(DebugV2),
	"debug_v3": hamiltonian.GraphOnly(DebugV3),
	"debug_v4": hamiltonian.GraphOnly(DebugV4),
	"debug_v5": hamiltonian.GraphOnly(DebugV5),
	"debug_v6": hamiltonian.GraphOnly(DebugV6),
	"debug_v8": hamiltonian.GraphOnly(DebugV8),
}

// Returns the solver for `version`. An empty string selects DEFAULT_VERSION.
func GetSolver(version string) (solvers.SolverFunc, error) {
	if version == "" {
		version = DEFAULT_VERSION
	}

	solve, ok := versions[version]
	if !ok {
		return nil, fmt.Errorf("Invalid solver version %q. Expected: v1 to v6 or v8, or debug_v1 to debug_v6 or debug_v8", version)
	}

	return solve, nil
}
