package branchpruner

import (
	"backend/lib/structures/bfs"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime"
	"slices"
)

// Set the BRANCH_PRUNE_STATS environment variable to have DebugV1 print, when it returns, one JSON line to stderr with
// what `prune` and `repair` did (see runStats). It's for finding where the work goes on large graphs
var statsEnv = os.Getenv("BRANCH_PRUNE_STATS") != ""

// Set the BRANCH_PRUNE_TRACE environment variable to have DebugV1 print to stderr, as it runs, which step it's on and
// the heap in use (see trace). Unlike the stats line, it's there even when the process is killed mid-run
var traceEnv = os.Getenv("BRANCH_PRUNE_TRACE") != ""

// Whether the running call counts and traces. Only DebugV1 sets them, for its own call, so FinalV1 never does either.
// The counters are shared by the package: DebugV1 isn't for concurrent use
var statsOn, traceOn bool

// The trace's clock comes from the log package: the solver itself still never reads the time
var tracer = log.New(os.Stderr, "branch: ", log.Ltime|log.Lmicroseconds)

// Prints one trace line, prefixed with the heap in use, when traceOn. Its arguments are evaluated either way: guard
// expensive ones with `if traceOn`
// Function created by claude
func trace(format string, args ...any) {
	if !traceOn {
		return
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	tracer.Printf("[heap %4d MB] "+format, append([]any{m.HeapAlloc >> 20}, args...)...)
}

// What one DebugV1 call did. Counts, not times: solvers don't time themselves, ExecuteSolver does
type runStats struct {
	Vertices   uint32 `json:"vertices"`
	Edges      uint32 `json:"edges"`
	Root       uint32 `json:"root"`
	Phase      string `json:"phase"` // where DebugV1 returned: prune, repair or done
	Found      bool   `json:"found"`
	Err        string `json:"err,omitempty"`
	SeenResets int    `json:"seen_resets,omitempty"` // times repair's seen set reached SEEN_CAP and was emptied

	Passes   int `json:"passes"`   // prune's passes over the branches
	Takes    int `json:"takes"`    // successful takes in those passes
	Searched int `json:"searched"` // lines searchLine expanded, prune and repair together

	PruneSearched int        `json:"prune_searched"` // lines searchLine expanded before repair started
	Line          []uint32   `json:"line"`           // after prune: one end, …, the root, …, the other end. Nil if not a line
	Pieces        [][]uint32 `json:"pieces"`         // after prune: each detached piece from top to tail
	Merged        bool       `json:"merged"`         // repair's first mergePieces joined something
	Proved        bool       `json:"proved"`         // the forced edges proved there's no cycle, before prune or in repair
	Forced        int        `json:"forced"`         // vertices whose two edges are forced
	Dropped       int        `json:"dropped"`        // edges no Hamiltonian cycle can use, taken out before prune
	Lines         int        `json:"lines"`          // lines repair reached and tried moves on
	TriesPlanned  int        `json:"tries_planned"`  // tries the lines reached plan: one per cross edge and move
	Tries         int        `json:"tries"`          // tries started
	Moved         int        `json:"moved"`          // tries whose move applied, so they ran extendMerged
	Seen          int        `json:"seen"`           // shapes in repair's seen set

	Copies     int            `json:"copies"`       // trees copied: nextLines' candidates, repair's tries and searches
	RotTries   int            `json:"rot_tries"`    // rotations nextLines tried, applied or not
	Generated  int            `json:"generated"`    // lines nextLines produced (rotations that applied)
	DupEnds    int            `json:"dup_ends"`     // produced lines dropped: their pair of ends was already in that search
	DupShape   int            `json:"dup_shape"`    // produced lines dropped: their shape was already in `seen`
	Gives      int            `json:"gives"`        // pieces give hung back on the tree
	Extensions int            `json:"extensions"`   // pieces extendLine hung at an end of the line
	Joins      int            `json:"joins"`        // pairs of pieces mergePieces joined
	MoveTries  map[string]int `json:"move_tries"`   // repair's tries per move (flip, swap)
	MoveDone   map[string]int `json:"move_applied"` // repair's tries per move whose move applied

	PassLog   []passRec   `json:"pass_log"`   // every pass of prune's walk
	SearchLog []searchRec `json:"search_log"` // every searchLine outside repair's moves, in order
	MoveLog   []moveRec   `json:"move_log"`   // every move repair applied, in order, with the searches it led to
}

// One pass of prune's walk
type passRec struct {
	Takes    int  `json:"takes"`
	Gives    int  `json:"gives"`
	Detached int  `json:"detached"` // pieces left after the pass
	Moved    bool `json:"moved"`
}

// One searchLine call. Depths count rotations from the line the search started on
type searchRec struct {
	Phase      string `json:"phase"`       // prune or repair
	Goal       string `json:"goal"`        // touch (an end next to a piece), close (adjacent ends) or each (repair's moves)
	LineLen    int    `json:"line_len"`    // vertices on the line when it started
	Detached   int    `json:"detached"`    // pieces when it started
	Expanded   int    `json:"expanded"`    // lines taken off the queue
	Generated  int    `json:"generated"`   // lines nextLines produced from them
	DupEnds    int    `json:"dup_ends"`    // of those, dropped for their pair of ends
	DupShape   int    `json:"dup_shape"`   // of those, dropped for their shape
	Depth      int    `json:"depth"`       // deepest line expanded
	FoundDepth int    `json:"found_depth"` // depth of the line the goal held on, -1 if none
	Found      bool   `json:"found"`
}

// One move repair applied, and what the searches after it did
type moveRec struct {
	Line        int    `json:"line"`         // which line of repair's search it was tried on, from 1
	LineDepth   int    `json:"line_depth"`   // that line's rotations from the line prune left
	Kind        string `json:"kind"`         // flip or swap
	A           uint32 `json:"a"`            // the cross edge a ┄ c it used
	C           uint32 `json:"c"`            //
	Detached    int    `json:"detached"`     // pieces right after the move and mergePieces
	Searches    int    `json:"searches"`     // searchLine calls extendMerged made
	Expanded    int    `json:"expanded"`     // lines they expanded
	Generated   int    `json:"generated"`    // lines nextLines produced in them
	DupEnds     int    `json:"dup_ends"`     // dropped for their pair of ends
	DupShape    int    `json:"dup_shape"`    // dropped for their shape (seen across tries)
	MaxDepth    int    `json:"max_depth"`    // deepest line any of them expanded
	TouchDepths []int  `json:"touch_depths"` // depth of each search that found an end next to a piece
	CloseDepth  int    `json:"close_depth"`  // depth of the search that closed the line, -1 if none
	Extensions  int    `json:"extensions"`   // pieces hung at an end
	Joins       int    `json:"joins"`        // pieces joined
	LineAfter   int    `json:"line_after"`   // vertices on the line after extendMerged, 0 if not a line
	DetachedEnd int    `json:"detached_end"` // pieces after extendMerged
	Closed      bool   `json:"closed"`
}

// The counters of the DebugV1 call running now. Only written when statsOn
var stats runStats

// Read and written only when statsOn. searchGoal names the goal of the next searchLine call (its callers set it);
// searchDepth is the depth of the line searchLine is handing its goal; curMove, when not nil, is the move repair is
// running, and collects the searches and joins it leads to
var (
	searchGoal  string
	searchDepth int
	curMove     *moveRec
)

// Names the goal of the next searchLine call, for its searchRec
// Function created by claude
func setGoal(goal string) {
	if statsOn {
		searchGoal = goal
	}
}

// Adds a finished searchLine to the totals, and to the move running now or else to the search log
// Function created by claude
func recordSearch(r searchRec) {
	stats.Generated += r.Generated
	stats.DupEnds += r.DupEnds
	stats.DupShape += r.DupShape

	m := curMove
	if m == nil {
		stats.SearchLog = append(stats.SearchLog, r)
		return
	}

	m.Searches++
	m.Expanded += r.Expanded
	m.Generated += r.Generated
	m.DupEnds += r.DupEnds
	m.DupShape += r.DupShape
	m.MaxDepth = max(m.MaxDepth, r.Depth)
	if r.Found && r.Goal == "close" {
		m.CloseDepth = r.FoundDepth
	} else if r.Found {
		m.TouchDepths = append(m.TouchDepths, r.FoundDepth)
	}
}

// Vertices on the line through the root, 0 when the tree isn't a line
// Function created by claude
func lineLen(b *bfs.BfsTree, root uint32) int {
	_, _, count, ok := lineEnds(b, root)
	if !ok {
		return 0
	}
	return int(count)
}

// Records the line and the pieces `prune` left, and how many lines it searched
// Function created by claude
func recordPrune(b *bfs.BfsTree, root uint32) {
	stats.PruneSearched = stats.Searched
	stats.Line = lineOrder(b, root)
	for _, top := range b.Detached() {
		stats.Pieces = append(stats.Pieces, pieceChain(b, top))
	}
}

// The line through the root as one sequence: one end, …, the root, …, the other end. Nil when the tree isn't a line
// Function created by claude
func lineOrder(b *bfs.BfsTree, root uint32) []uint32 {
	if _, _, _, ok := lineEnds(b, root); !ok {
		return nil
	}

	var halves [2][]uint32
	for i, s := range b.Sons[root] {
		halves[i] = b.ChainBetween(s, b.TailOf(s))
	}
	slices.Reverse(halves[0])

	return slices.Concat(halves[0], []uint32{root}, halves[1])
}

// Prints `stats` as one JSON line to stderr, with DebugV1's answer
// Function created by claude
func printStats(found bool, err error) {
	stats.Found = found
	if err != nil {
		stats.Err = err.Error()
	}

	line, jsonErr := json.Marshal(stats)
	if jsonErr != nil {
		fmt.Fprintln(os.Stderr, "branchPruner stats:", jsonErr)
		return
	}
	fmt.Fprintln(os.Stderr, string(line))
}
