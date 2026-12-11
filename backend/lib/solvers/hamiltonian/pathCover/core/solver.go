// The path cover's solver: a starting line and pieces from a BFS tree, grown into one cycle by Pósa extension
// and rotation, segment insertion (Take) and path merging (Give), restarting from other roots when it gets stuck.

package core

import (
	"backend/lib/structures/graphs/graph"
	"context"
	"math"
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
	if err := Build(ctx, s, Stages(), restarts); err != nil {
		return Outcome{}, err
	}
	return s.Outcome(), nil
}

// Build runs stages on s until the line closes or they are stuck, and then starts over from another root, up to
// restarts more times: the starting line decides most of what the stages can do. Each new root is the vertex farthest
// from the roots already tried, so the tries spread over the graph and never repeat. Whatever the stages keep in s
// beyond the line and pieces, such as removed edges or failed windows, carries over.
func Build(ctx context.Context, s *State, stages []NamedStage, restarts int) error {
	var dist []uint32
	for try := 0; ; try++ {
		if err := Repeat(ctx, s, stages); err != nil || s.Status != NotFound || try >= restarts {
			return err
		}

		if dist == nil {
			dist = make([]uint32, s.N)
			for v := range dist {
				dist[v] = math.MaxUint32
			}
		}
		next, ok := FarthestRoot(s, dist)
		if !ok {
			return ctx.Err()
		}

		s.Line, s.Pieces, s.RotatedEnds = nil, nil, nil
		s.Start()
		s.Root = next
	}
}
