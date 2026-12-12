package branchingsolver

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	"backend/lib/structures/graphs/graph"
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"testing"
)

// DebugV1 gives the same status and cycle as SolverV1 on every known graph.
func TestDebugMatchesV1(t *testing.T) {
	for _, kg := range testgraphs.Known {
		g := testgraphs.FromEdges(t, graph.BIT_MAP, kg.N, kg.Edges)
		want, errV1 := SolverV1(context.Background(), g, RESTARTS)
		got, errDebug := DebugV1(context.Background(), g, RESTARTS)
		if (errV1 == nil) != (errDebug == nil) {
			t.Fatalf("%s: v1 error %v, debug error %v", kg.Name, errV1, errDebug)
		}
		if got.Status != want.Status || !slices.Equal(got.Cycle, want.Cycle) {
			t.Errorf("%s: debug (%v, %v), v1 (%v, %v)", kg.Name, got.Status, got.Cycle, want.Status, want.Cycle)
		}
	}
}

// With the stats on, DebugV1 prints one line that counts the stages a run used and the stage that closed it.
func TestDebugStats(t *testing.T) {
	prevEnv, prevOut := statsEnv, statsOut
	defer func() { statsEnv, statsOut = prevEnv, prevOut }()
	var buf bytes.Buffer
	statsEnv, statsOut = true, &buf

	tests := []struct {
		name     string
		n        uint32
		edges    [][2]uint32
		counted  string
		closedBy string
	}{
		{"K6", 6, testgraphs.Complete(6), "bfsLine", ""},
		{"a cycle", 5, testgraphs.Cycle(5), "propagate", "propagate"},
	}
	for _, tt := range tests {
		buf.Reset()
		g := testgraphs.FromEdges(t, graph.BIT_MAP, tt.n, tt.edges)
		out, err := DebugV1(context.Background(), g, RESTARTS)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}

		var line runStats
		if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
			t.Fatalf("%s: stats line %q: %v", tt.name, buf.String(), err)
		}
		if line.Vertices != tt.n || line.Status != out.Status.String() {
			t.Errorf("%s: line %+v, want %d vertices and status %v", tt.name, line, tt.n, out.Status)
		}
		if line.Moves[tt.counted] == 0 {
			t.Errorf("%s: moves %v, want %s counted", tt.name, line.Moves, tt.counted)
		}
		if out.Status == pathcover.Found && line.ClosedBy == "" {
			t.Errorf("%s: found, but closed_by is empty", tt.name)
		}
		if tt.closedBy != "" && line.ClosedBy != tt.closedBy {
			t.Errorf("%s: closed_by %q, want %q", tt.name, line.ClosedBy, tt.closedBy)
		}
	}
}
