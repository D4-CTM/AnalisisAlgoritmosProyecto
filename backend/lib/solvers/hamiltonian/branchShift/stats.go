package branchshift

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"encoding/json"
	"io"
	"os"
)

// Set the BRANCH_SHIFT_STATS environment variable to have DebugV1 print, when it returns, one JSON line with what the
// walk did (see runStats) to statsOut
var statsEnv = os.Getenv("BRANCH_SHIFT_STATS") != ""

// Where DebugV1 prints its line. A variable so tests can read it
var statsOut io.Writer = os.Stderr

// What one DebugV1 call did. Counts, not times: solvers don't time themselves, ExecuteSolver does
type runStats struct {
	Vertices uint32 `json:"vertices"`
	Edges    uint32 `json:"edges"`
	Found    bool   `json:"found"`
	Err      string `json:"err,omitempty"`
	// Why it returned: closed (the line holds every vertex and its tail touches the root), stuck (the line stopped
	// growing and every reachable tail was seen), disconnected, or error
	Stop string `json:"stop"`
	// Vertices on the line when it returned: equal to `vertices` means only the closing failed
	LineLen   uint32 `json:"line_len"`
	Passes    int    `json:"passes"`    // passes of the walk
	Takes     int    `json:"takes"`     // stretches taken into the line
	Hangs     int    `json:"hangs"`     // branches hung under the line's tail
	Rotations int    `json:"rotations"` // rotations of the line's tail
}

// The running DebugV1 call's counters; nil outside it, so V1 never counts. Shared by the package: DebugV1 isn't for
// concurrent use
var stats *runStats

// V1 with its stats on, for benchmarks: with BRANCH_SHIFT_STATS set it prints one JSON line when it returns.
// Same answers as V1. Not for concurrent use
// Function created by claude
func DebugV1(ctx context.Context, g graph.Graph) (found bool, err error) {
	if !statsEnv {
		return V1(ctx, g)
	}

	stats = &runStats{Vertices: g.Vertices(), Edges: g.Edges()}
	defer func() {
		stats.Found = found
		if err != nil {
			stats.Stop, stats.Err = "error", err.Error()
		}
		if line, jsonErr := json.Marshal(stats); jsonErr == nil {
			statsOut.Write(append(line, '\n'))
		}
		stats = nil
	}()

	return V1(ctx, g)
}
