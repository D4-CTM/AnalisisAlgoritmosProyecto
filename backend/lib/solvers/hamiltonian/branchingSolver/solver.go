package branchingsolver

import (
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	reductions "backend/lib/solvers/hamiltonian/reductions/core"
	windows "backend/lib/solvers/hamiltonian/windows/core"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
)

// Solve is the whole solver, top to bottom:
//  1. reduce: remove edges no Hamiltonian cycle can use, or prove there is no cycle;
//  2. split: if two vertices cut the graph in two, solve each side on its own and glue the paths;
//  3. build: grow one line through every vertex, repairing it when it gets stuck, until its ends touch, starting over
//     from new roots when it stays stuck.
//
// Every stage is a pathcover.Stage listed in cfg, taken from the package of the algorithm it belongs to: reductions,
// pathCover or windows. See DefaultConfig for the order.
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

// solve runs the three steps on s. reductions.Split calls it again on each side of a cut.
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

	// 3. Build, restarting from other roots when it gets stuck.
	return pathcover.Build(ctx, s, cfg.Build, cfg.Restarts, cfg.HubsLast)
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
	// Restarts is how many more times the build starts over after it gets stuck, each time from a root drawn from
	// the seeded random generator.
	Restarts int
	// HubsLast builds each try without the edges of the hubs (vertices of far more than the median degree) first,
	// and lets the hubs in once that build is stuck.
	HubsLast bool
}

// DefaultConfig runs every stage, in this order, from the highest-degree vertex with seed 0, and restarts a stuck build
// up to 100 times, each from a root drawn from the seeded random generator.
func DefaultConfig() Config {
	return Config{
		Reduce: reductions.Stages(), // propagate, cutVertex, twoCut
		Build: []pathcover.NamedStage{
			{Name: "bfsLine", Run: pathcover.BfsLine},       // the first line and pieces, from a BFS tree
			{Name: "extend", Run: pathcover.Extend},         // append a piece at an end of the line
			{Name: "take", Run: pathcover.Take},             // insert a stretch of a piece between two line vertices
			{Name: "give", Run: pathcover.Give},             // join two pieces end to end
			{Name: "closeWindow", Run: windows.CloseWindow}, // exact search to make a complete line's ends touch
			{Name: "rotate", Run: pathcover.Rotate},         // Pósa rotation: same line, new end
			{Name: "window", Run: windows.Window},           // exact search to fit a piece into a stretch of the line
			{Name: "windowReach", Run: windows.WindowReach}, // the same, with pieces reached through other pieces
		},
		Split:    true,
		Root:     -1,
		Restarts: 100,
	}
}
