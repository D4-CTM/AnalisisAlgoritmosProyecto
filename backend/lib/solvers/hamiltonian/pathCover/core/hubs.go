package core

import (
	"context"
	"slices"
)

// HUB_FACTOR makes a vertex a hub when its degree is at least HUB_FACTOR times the median degree.
const HUB_FACTOR = 3

// Hubs returns the vertices whose degree is at least HUB_FACTOR times the median degree, as a mask, or nil when there
// are none. A Hamiltonian cycle uses only 2 edges at a hub, so most of its edges are traps for the build.
func Hubs(s *State) Bitset {
	degrees := make([]int, s.N)
	for v := range uint32(s.N) {
		degrees[v] = s.Degree(v)
	}
	sorted := slices.Sorted(slices.Values(degrees))
	limit := HUB_FACTOR * sorted[s.N/2]

	var hubs Bitset
	for v, d := range degrees {
		if d >= limit {
			if hubs == nil {
				hubs = NewBitset(s.N)
			}
			hubs.Add(uint32(v))
		}
	}

	return hubs
}

// BuildWithoutHubs runs `stages` on s with every unforced edge at a hub hidden, so the line is first built on the rest
// of the graph, where the cheap moves work, and only then are the hubs let in to join what is left. A root that is a
// hub is moved to the non-hub of highest degree. The edges come back before it returns, and the memos that assumed
// fixed edges are cleared.
func BuildWithoutHubs(ctx context.Context, s *State, stages []NamedStage, hubs Bitset) error {
	var hidden [][2]uint32
	for h := range hubs.All() {
		for u := range s.Adj[h].All() {
			if !s.Forced[h].Has(u) && (!hubs.Has(u) || h < u) {
				hidden = append(hidden, [2]uint32{h, u})
			}
		}
	}
	for _, e := range hidden {
		s.RemoveEdge(e[0], e[1])
	}
	s.FailedWindows, s.RotatedEnds = nil, nil

	if hubs.Has(s.Root) {
		for v := range uint32(s.N) {
			if !hubs.Has(v) && (hubs.Has(s.Root) || s.Degree(v) > s.Degree(s.Root)) {
				s.Root = v
			}
		}
	}

	err := Repeat(ctx, s, stages)

	for _, e := range hidden {
		s.Adj[e[0]].Add(e[1])
		s.Adj[e[1]].Add(e[0])
	}
	s.FailedWindows, s.RotatedEnds = nil, nil

	return err
}
