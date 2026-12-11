package branchingsolver

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/structures/graphs/graph"
	"context"
	"encoding/json"
	"io"
	"os"
)

// Set the BRANCHING_STATS environment variable to have DebugV1 print one JSON line per run (see runStats).
var statsEnv = os.Getenv("BRANCHING_STATS") != ""

// Where DebugV1 prints its line. A variable so tests can read it.
var statsOut io.Writer = os.Stderr

// runStats is the line DebugV1 prints: the graph's size, the answer, and the State's Stats.
type runStats struct {
	Vertices uint32         `json:"vertices"`
	Edges    uint32         `json:"edges"`
	Status   string         `json:"status"`
	Error    string         `json:"error,omitempty"`
	ClosedBy string         `json:"closed_by,omitempty"`
	BestLine int            `json:"best_line"`
	Moves    map[string]int `json:"moves"`
}

// DebugV1 is SolverV1 with its stats printed: with BRANCHING_STATS set, it prints one JSON line to statsOut when it
// returns, with how many times each stage made progress and each search event happened (pathcover.Stats). Same
// answers as SolverV1.
//
// Function created by claude
func DebugV1(ctx context.Context, g graph.Graph, restarts int) (pathcover.Outcome, error) {
	return debug(ctx, g, pathcover.BfsLine, restarts)
}

// SolverDfs is SolverV1 with the first line and pieces of every try taken from a DFS tree (pathcover.DfsLine) instead
// of a BFS tree. It prints its stats like DebugV1. It exists to measure what the BFS tree adds.
//
// Function created by claude
func SolverDfs(ctx context.Context, g graph.Graph, restarts int) (pathcover.Outcome, error) {
	return debug(ctx, g, pathcover.DfsLine, restarts)
}

// SolverNoTree is SolverV1 with no tree at all: every try starts with every vertex its own piece, and extend starts the
// line at the root. It prints its stats like DebugV1. It exists to measure what a starting tree adds.
//
// Function created by claude
func SolverNoTree(ctx context.Context, g graph.Graph, restarts int) (pathcover.Outcome, error) {
	return debug(ctx, g, func(*pathcover.State) bool { return false }, restarts)
}

// debug runs the solver with `start` and `restarts` and, with BRANCHING_STATS set, prints its stats line.
func debug(ctx context.Context, g graph.Graph, start func(*pathcover.State) bool, restarts int) (pathcover.Outcome, error) {
	s, err := run(ctx, g, start, restarts)
	out := pathcover.Outcome{}
	if err == nil {
		out = s.Outcome()
	}
	if !statsEnv {
		return out, err
	}

	line := runStats{Vertices: g.Vertices(), Edges: g.Edges(), Status: out.Status.String()}
	if err != nil {
		line.Error = err.Error()
	}
	if s != nil {
		line.Moves = s.Stats.Moves
		line.BestLine = s.Stats.BestLine
		if out.Status == pathcover.Found {
			line.ClosedBy = s.Stats.ClosedBy
		}
	}
	b, _ := json.Marshal(line)
	statsOut.Write(append(b, '\n'))

	return out, err
}
