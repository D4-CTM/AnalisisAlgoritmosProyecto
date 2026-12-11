// Package core is the branching solver itself: Solve, its configuration, and every stage, one idea per file.
package core

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	reductions "backend/lib/solvers/hamiltonian/reductions/core"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math"
)

// Solve is the whole solver, top to bottom:
//  1. reduce: remove edges no Hamiltonian cycle can use, or prove there is no cycle;
//  2. split: if two vertices cut the graph in two, solve each side on its own and glue the paths;
//  3. build: grow one line through every vertex, repairing it when it gets stuck, until its ends touch, starting over
//     from new roots when it stays stuck.
//
// Every stage is a func(*pathcover.State) bool listed in cfg; see DefaultConfig for the order.
func Solve(ctx context.Context, g graph.Graph, cfg Config) (pathcover.Outcome, error) {
	s, err := pathcover.NewState(g, cfg.Seed)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}
	if cfg.Root >= s.N {
		return pathcover.Outcome{}, fmt.Errorf("root %d is out of range for %d vertices", cfg.Root, s.N)
	}
	if cfg.Root >= 0 {
		s.Root = uint32(cfg.Root)
	}

	if err := solve(ctx, s, cfg); err != nil {
		return pathcover.Outcome{}, err
	}
	return s.Outcome(), nil
}

// solve runs the three steps on s. split calls it again on each side of a cut.
func solve(ctx context.Context, s *pathcover.State, cfg Config) error {
	s.SetContext(ctx)

	// 1. Reduce.
	if err := pathcover.Repeat(ctx, s, cfg.Reduce); err != nil || s.Status != pathcover.NotFound {
		return err
	}

	// 2. Split. When it applies, the two sides settle the answer, so there is nothing to build.
	if cfg.Split {
		solveSide := func(ctx context.Context, c *pathcover.State) error { return solve(ctx, c, cfg) }
		reduceSide := func(ctx context.Context, c *pathcover.State) error {
			c.SetContext(ctx)
			return pathcover.Repeat(ctx, c, cfg.Reduce)
		}
		if didSplit, err := reductions.Split(ctx, s, cfg.Seed, solveSide, reduceSide); didSplit || err != nil {
			return err
		}
	}

	// 3. Build. When it gets stuck, start over from another root, up to cfg.Restarts more times: the starting line
	// decides most of what the stages can do. Each new root is the vertex farthest from the roots already tried
	// (farthestRoot), so the tries spread over the graph and never repeat; the reduced graph and the failed windows
	// carry over.
	var dist []uint32
	for try := 0; ; try++ {
		if err := pathcover.Repeat(ctx, s, cfg.Build); err != nil || s.Status != pathcover.NotFound || try >= cfg.Restarts {
			return err
		}

		if dist == nil {
			dist = make([]uint32, s.N)
			for v := range dist {
				dist[v] = math.MaxUint32
			}
		}
		next, ok := farthestRoot(s, dist)
		if !ok {
			return ctx.Err()
		}

		s.Line, s.Pieces, s.RotatedEnds = nil, nil, nil
		s.Start()
		s.Root = next
	}
}

// Config chooses what Solve runs. Leaving a stage out of either list switches it off.
type Config struct {
	// Reduce runs before anything is built; its stages only remove edges or settle the answer.
	Reduce []pathcover.NamedStage
	// Build grows and repairs the line, after the reductions.
	Build []pathcover.NamedStage
	// Split solves the graph through its most balanced 2-vertex cut, one child per side, once the reductions are done.
	Split bool
	// Seed fixes every random choice of the run.
	Seed uint64
	// Root is the vertex the line starts from; a negative value picks the vertex of highest degree.
	Root int
	// Restarts is how many more times the build starts over after it gets stuck, each time from the vertex farthest
	// from the roots already tried.
	Restarts int
}

// DefaultConfig runs every stage, in this order, from the highest-degree vertex with seed 0, and restarts a stuck build
// up to 100 times, each from the vertex farthest from the roots tried before.
func DefaultConfig() Config {
	return Config{
		Reduce: reductions.Stages(), // propagate, cutVertex, twoCut
		Build: []pathcover.NamedStage{
			{Name: "bfsLine", Run: bfsLine},         // the first line and pieces, from a BFS tree
			{Name: "extend", Run: extend},           // append a piece at an end of the line
			{Name: "take", Run: take},               // insert a stretch of a piece between two line vertices
			{Name: "give", Run: give},               // join two pieces end to end
			{Name: "closeWindow", Run: closeWindow}, // exact search to make a complete line's ends touch
			{Name: "rotate", Run: rotate},           // Pósa rotation: same line, new end
			{Name: "window", Run: window},           // exact search to fit a piece into a stretch of the line
			{Name: "windowReach", Run: windowReach}, // the same, with pieces reached through other pieces
		},
		Split:    true,
		Root:     -1,
		Restarts: 100,
	}
}
