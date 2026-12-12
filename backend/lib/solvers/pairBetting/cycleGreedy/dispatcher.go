package cyclegreedy

import (
	"backend/lib/solvers"
	pairbetting "backend/lib/solvers/pairBetting"
	"fmt"
)

// Version used when the request doesn't name one.
const DEFAULT_VERSION = "v1"

// Every version takes `(inst pairbets.Instance, target float64)` and an optional `out *[]uint32`
// filled with the indices of the accepted orders when the answer is true.
var versions = map[string]solvers.SolverFunc{
	"v1": pairbetting.InstanceAndTarget(SolverV1),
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
