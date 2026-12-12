package coreswap

import (
	"encoding/json"
	"os"
)

var statsEnv = os.Getenv("CORE_SWAP_STATS") != ""

var (
	statsOn bool
	stats   runStats
)

// Per-run instrumentation for DebugV1, printed as one JSON line to stderr when CORE_SWAP_STATS is set.
type runStats struct {
	Vertices     uint32 `json:"vertices"`
	Edges        uint32 `json:"edges"`
	K            uint32 `json:"k"`
	CoreAlive    uint32 `json:"core_alive"`
	ColorsUsed   uint32 `json:"colors_used"`
	SeedsTried   uint32 `json:"seeds_tried"`
	BestGreedy   uint32 `json:"best_greedy"`
	RepairSteps  int    `json:"repair_steps"`
	SwapsApplied int    `json:"swaps_applied"`
	Phase        string `json:"phase"`
	Found        bool   `json:"found"`
	Error        string `json:"error,omitempty"`
}

func printStats(found bool, err error) {
	stats.Found = found
	if err != nil {
		stats.Error = err.Error()
	}
	b, _ := json.Marshal(stats)
	os.Stderr.Write(append(b, '\n'))
}
