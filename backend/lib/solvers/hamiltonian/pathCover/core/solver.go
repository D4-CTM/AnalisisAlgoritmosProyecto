// The path cover's solver: a starting line and pieces from a BFS tree, grown into one cycle by Pósa extension
// and rotation, segment insertion (Take) and path merging (Give), restarting from other roots when it gets stuck.

package core

import (
	"backend/lib/structures/graphs/graph"
	"context"
)

// Stages returns the path-cover moves in the order they run, cheapest first.
func Stages() []NamedStage {
	return []NamedStage{
		{Name: "bfsLine", Run: BfsLine}, // the first line and pieces, from a BFS tree
		{Name: "extend", Run: Extend},   // append a piece at an end of the line
		{Name: "take", Run: Take},       // insert a stretch of a piece between two line vertices
		{Name: "give", Run: Give},       // join two pieces end to end
		{Name: "rotate", Run: Rotate},   // Pósa rotation: same line, new end
	}
}

// Solve builds a Hamiltonian cycle of g with the path-cover moves alone, from the highest-degree vertex and then up to
// restarts other roots. It never proves that no cycle exists.
func Solve(ctx context.Context, g graph.Graph, restarts int) (Outcome, error) {
	s, err := NewState(g, 0)
	if err != nil {
		return Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return Outcome{}, err
	}

	s.SetContext(ctx)
	if err := Build(ctx, s, Stages(), restarts, false); err != nil {
		return Outcome{}, err
	}
	return s.Outcome(), nil
}

// Build runs stages on s until the line closes or they are stuck, and then starts over from another root, up to
// restarts more times: the starting line decides most of what the stages can do. Each new root is drawn from s.Rand,
// so the seed fixes the whole run. Whatever the stages keep in s beyond the line and pieces, such as removed edges or
// failed windows, carries over.
//
// With `hubsLast`, every try first builds without the hubs' edges (BuildWithoutHubs), then goes on with them; a graph
// without hubs builds as if it were off.
func Build(ctx context.Context, s *State, stages []NamedStage, restarts int, hubsLast bool) error {
	var hubs Bitset
	if hubsLast {
		hubs = Hubs(s)
	}

	for try := 0; ; try++ {
		if hubs != nil {
			if err := BuildWithoutHubs(ctx, s, stages, hubs); err != nil {
				return err
			}
		}
		if err := Repeat(ctx, s, stages); err != nil || s.Status != NotFound || try >= restarts {
			return err
		}

		s.Line, s.Pieces, s.RotatedEnds = nil, nil, nil
		s.Start()
		s.Root = uint32(s.Rand.IntN(s.N))
	}
}
