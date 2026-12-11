package core

import "context"

// Stage is one idea of a solver. It reads and changes only the State, and reports whether it made progress.
type Stage func(s *State) (progress bool)

// NamedStage pairs a stage with the name the benchmark and the ablation flags use for it.
type NamedStage struct {
	Name string
	Run  Stage
}

// Repeat runs the stages in order, and whenever one makes progress it starts again from the first, so the cheap
// stages always go before the expensive ones. It stops when the line closes into a cycle, a stage settles the answer,
// or no stage makes progress. It returns ctx.Err() once the context is done.
func Repeat(ctx context.Context, s *State, stages []NamedStage) error {
	for ctx.Err() == nil && !s.CloseIfDone() && s.Status == NotFound {
		progress := false
		for _, stage := range stages {
			if progress = stage.Run(s); progress || s.Status != NotFound {
				break
			}
		}
		if !progress {
			break
		}
	}

	// A stage that stopped on the context reports no progress, so the loop may have ended without noticing.
	return ctx.Err()
}
