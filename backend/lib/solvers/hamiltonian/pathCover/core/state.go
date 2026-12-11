// Package core is the path cover: the State every Hamiltonian solver works on (one line grown through the graph, the
// pieces off it, and the helpers that move vertices between them), the stage loop, the three-valued Outcome, and the
// deterministic moves that merge the cover into one cycle. The other solvers (posa, reductions, windows,
// branchingSolver) import this package for the State.
package core

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
)

// CtxCheckMask makes a hot loop check its context every 2^16 steps.
const CtxCheckMask = 1<<16 - 1

// NoIndex marks a vertex that is not in a piece (in PieceOf), so it is on the line.
const NoIndex int32 = -1

// State is everything the stages share. Every vertex is on the line or in exactly one piece.
type State struct {
	N int
	// Adj holds the edges still usable; reductions remove edges, nothing adds them.
	Adj []Bitset
	// Forced holds the edges every Hamiltonian cycle must use, a subset of Adj.
	Forced []Bitset
	// Line is the path being grown into the cycle.
	Line []uint32
	// Pos is each vertex's index on Line, or in its piece when it is off the line, so both lookups are O(1).
	Pos []int32
	// Pieces are the paths off the line; a single vertex is a piece of length 1.
	Pieces [][]uint32
	// PieceOf is the index in Pieces of each off-line vertex, or NoIndex when it is on the line. It is what tells the
	// two meanings of Pos apart.
	PieceOf []int32
	// Root is where the line starts to be built from.
	Root uint32
	// Status stays NotFound until a stage proves there is no cycle or closes one.
	Status Status
	// Cycle is the closed line, in local labels, once Status is Found.
	Cycle []uint32
	// Label maps each local vertex to the vertex of the input graph; pieces of a split renumber their vertices.
	Label []uint32
	// Rand is the only source of randomness, so a seed fixes the whole run.
	Rand *rand.Rand
	// RotatedEnds holds the vertices that have been an end of the line since it last changed length; rotations never
	// return to them, which bounds how many rotations a line of one length gets.
	RotatedEnds Bitset
	// RotatedAt is the line length RotatedEnds belongs to.
	RotatedAt int
	// FailedWindows holds the window searches that found no path, keyed by the window's vertices, ends and inner
	// piece vertices. Building never changes Adj, so the same search would fail again and is skipped.
	FailedWindows map[string]bool

	// ctx is the run's context, read through Tick so long loops inside a stage can stop.
	ctx     context.Context
	steps   uint64
	stopped bool
}

// NewState builds the starting state of g: every edge usable, none forced, an empty line and every vertex its own
// piece. The root is the vertex of highest degree, the lowest label on a tie.
func NewState(g graph.Graph, seed uint64) (*State, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	s := NewEmptyState(int(g.Vertices()), seed)
	for v := range uint32(s.N) {
		neighbours, _, err := g.UnweightedNeighboors(v, -1)
		if err != nil {
			return nil, fmt.Errorf("reading the neighbours of vertex %d: %w", v, err)
		}
		for u := range neighbours {
			s.Adj[v].Add(u)
		}
	}

	s.Start()
	return s, nil
}

// NewEmptyState allocates the state of a graph with n vertices and no edges, labelled as itself.
func NewEmptyState(n int, seed uint64) *State {
	s := &State{
		N:      n,
		Adj:    make([]Bitset, n),
		Forced: make([]Bitset, n),
		Label:  make([]uint32, n),
		Rand:   rand.New(rand.NewPCG(seed, 0)),
	}
	for v := range uint32(n) {
		s.Adj[v] = NewBitset(n)
		s.Forced[v] = NewBitset(n)
		s.Label[v] = v
	}

	return s
}

// Start makes every vertex its own piece and picks the root once the edges are in: the vertex of highest degree, the
// lowest label on a tie.
func (s *State) Start() {
	for v := range uint32(s.N) {
		s.Pieces = append(s.Pieces, []uint32{v})
		if s.Degree(v) > s.Degree(s.Root) {
			s.Root = v
		}
	}

	s.Reindex()
}

// SetContext makes Tick read ctx from now on.
func (s *State) SetContext(ctx context.Context) {
	s.ctx = ctx
}

// Tick counts one step of work and reports whether the run may go on. It reads the context every 2^16 steps; once it
// says stop, it keeps saying so, and the stage should return at once.
func (s *State) Tick() bool {
	s.steps++
	if s.steps&CtxCheckMask == 0 && s.ctx != nil && s.ctx.Err() != nil {
		s.stopped = true
	}

	return !s.stopped
}

// Stopped reports whether Tick has seen the context end.
func (s *State) Stopped() bool {
	return s.stopped
}

// RemoveEdge deletes the edge u-v, forced or not.
func (s *State) RemoveEdge(u, v uint32) {
	s.Adj[u].Remove(v)
	s.Adj[v].Remove(u)
	s.Forced[u].Remove(v)
	s.Forced[v].Remove(u)
}

// HasEdge reports whether the edge u-v is still usable.
func (s *State) HasEdge(u, v uint32) bool {
	return s.Adj[u].Has(v)
}

// Degree returns how many usable edges v has.
func (s *State) Degree(v uint32) int {
	return s.Adj[v].Count()
}

// Reindex rebuilds Pos and PieceOf from Line and Pieces, after a stage rewrote either of them wholesale.
func (s *State) Reindex() {
	s.Pos = resetIndex(s.Pos, s.N)
	s.PieceOf = resetIndex(s.PieceOf, s.N)

	for i, v := range s.Line {
		s.Pos[v] = int32(i)
	}
	for p, piece := range s.Pieces {
		for j, v := range piece {
			s.PieceOf[v] = int32(p)
			s.Pos[v] = int32(j)
		}
	}
}

// resetIndex returns idx sized to n with every entry set to NoIndex, reusing its memory when it is large enough.
func resetIndex(idx []int32, n int) []int32 {
	if cap(idx) < n {
		idx = make([]int32, n)
	}
	idx = idx[:n]

	for i := range idx {
		idx[i] = NoIndex
	}

	return idx
}

// CheckDegrees fails on a vertex with fewer than 2 edges, the early stop every Hamiltonian solver shares.
func (s *State) CheckDegrees() error {
	for v := range uint32(s.N) {
		if s.Degree(v) < 2 {
			return fmt.Errorf("vertex #%d needs more than 1 edges", v)
		}
	}

	return nil
}

// CloseIfDone marks the run Found when the line holds every vertex and its ends touch, and reports whether the run
// is Found.
func (s *State) CloseIfDone() bool {
	if s.Status == Found {
		return true
	}

	n := len(s.Line)
	if n != s.N || n < 3 || !s.HasEdge(s.Line[0], s.Line[n-1]) {
		return false
	}

	s.Status = Found
	s.Cycle = slices.Clone(s.Line)
	return true
}

// Outcome translates the State's answer into an Outcome in the input graph's labels.
func (s *State) Outcome() Outcome {
	out := Outcome{Status: s.Status}
	for _, v := range s.Cycle {
		out.Cycle = append(out.Cycle, s.Label[v])
	}

	return out
}
