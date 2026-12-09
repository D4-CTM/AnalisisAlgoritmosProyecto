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
	// growing and every reachable tail was seen), disconnected, cut (a cut vertex: no cycle), tough (a 2-vertex cut with
	// 3 or more sides: no cycle), or error. After splits (V3), Stop and LineLen are those of the last piece solved
	Stop string `json:"stop"`
	// Vertices on the line when it returned: equal to `vertices` means only the closing failed
	LineLen   uint32 `json:"line_len"`
	Passes    int    `json:"passes"`    // passes of the walk
	Takes     int    `json:"takes"`     // stretches taken into the line
	Hangs     int    `json:"hangs"`     // branches hung under the line's tail
	Rotations int    `json:"rotations"` // rotations of the line's tail
	Repairs   int    `json:"repairs"`   // vertices placed on the line by window repair (V2)
	Closes    int    `json:"closes"`    // complete lines closed by rewiring their last stretch (V2)
	Splits    int    `json:"splits"`    // graphs split in two at a 2-vertex cut (V3); the counts above add up over the pieces
	// Vertices on the line of the fresh DFS, before any move. After splits, the last piece's
	StartLen uint32 `json:"start_len"`
	// The last repair call (V2), the one that found nothing when the walk stopped as stuck, sorts every vertex off the
	// line into one of these: no neighbour on the line, line neighbours more than MAX_WINDOW apart, or windows searched
	// with no path
	Untouched int `json:"untouched"`
	TooWide   int `json:"too_wide"`
	NoPath    int `json:"no_path"`
	// V5: lines (paths) from the tree's branches, how many were left after the P stage and at the stop, the merges each
	// stage made, the exact searches the NP stage ran, and the sizes of the lines left. Stop is closed, open (one line,
	// ends apart) or stuck (more than one line). After splits, the last piece's, except the merge and search counts
	LinesStart   int `json:"lines_start"`
	LinesAfterP  int `json:"lines_after_p"`
	LinesEnd     int `json:"lines_end"`
	PMerges      int `json:"p_merges"`
	NPMerges     int `json:"np_merges"`
	NPTries      int `json:"np_tries"`
	LargestLeft  int `json:"largest_left"`
	SmallestLeft int `json:"smallest_left"`
	// V5: lines closed by closeByRotations, the P stage's search over the rotations of both ends
	RotationCloses int `json:"rotation_closes"`
	// V6: edges propagate forced and deleted, over every piece. Stop is forced when the forcing met a contradiction
	ForcedEdges  int `json:"forced_edges"`
	RemovedEdges int `json:"removed_edges"`
}

// The running DebugV1 call's counters; nil outside it, so V1 never counts. Shared by the package: DebugV1 isn't for
// concurrent use
var stats *runStats

// V1 with its stats on, for benchmarks: with BRANCH_SHIFT_STATS set it prints one JSON line when it returns.
// Same answers as V1. Not for concurrent use
// Function created by claude
func DebugV1(ctx context.Context, g graph.Graph) (bool, error) {
	return debug(ctx, g, V1)
}

// V2 with its stats on, as DebugV1. Same answers as V2. Not for concurrent use
// Function created by claude
func DebugV2(ctx context.Context, g graph.Graph) (bool, error) {
	return debug(ctx, g, V2)
}

// V3 with its stats on, as DebugV1. Same answers as V3. Not for concurrent use
// Function created by claude
func DebugV3(ctx context.Context, g graph.Graph) (bool, error) {
	return debug(ctx, g, V3)
}

// V4 with its stats on, as DebugV1. Same answers as V4. Not for concurrent use
// Function created by claude
func DebugV4(ctx context.Context, g graph.Graph) (bool, error) {
	return debug(ctx, g, V4)
}

// V5 with its stats on, as DebugV1. Same answers as V5. Not for concurrent use
// Function created by claude
func DebugV5(ctx context.Context, g graph.Graph) (bool, error) {
	return debug(ctx, g, V5)
}

// V6 with its stats on, as DebugV1. Same answers as V6. Not for concurrent use
// Function created by claude
func DebugV6(ctx context.Context, g graph.Graph) (bool, error) {
	return debug(ctx, g, V6)
}

// V8 with its stats on, as DebugV1. Same answers as V8. Not for concurrent use
// Function created by claude
func DebugV8(ctx context.Context, g graph.Graph) (bool, error) {
	return debug(ctx, g, V8)
}

// debug runs `solve` on `g`, and with BRANCH_SHIFT_STATS set prints one JSON line with what it did when it returns.
// Function created by claude
func debug(ctx context.Context, g graph.Graph, solve func(context.Context, graph.Graph) (bool, error)) (found bool, err error) {
	if !statsEnv {
		return solve(ctx, g)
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

	return solve(ctx, g)
}
