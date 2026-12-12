package core

// Stats counts what a run did: how often each stage made progress and how often each search event happened. Counting
// never changes an answer; only the debug versions print it.
//
// Function created by claude
type Stats struct {
	// Moves maps a stage or event name to how many times it happened.
	Moves map[string]int `json:"moves"`
	// ClosedBy is the stage whose progress closed the cycle ("propagate" when the forced edges formed it). It only
	// means something once the run is Found.
	ClosedBy string `json:"closed_by"`
	// BestLine is the most vertices the line held at once, over every try: equal to the vertex count means some line
	// covered the graph and only the closing failed.
	BestLine int `json:"best_line"`
	// last is the last stage that made progress.
	last string
}

// Moved counts one successful call of `stage` and remembers it as the last stage that made progress.
func (s *State) Moved(stage string) {
	s.Stats.Moves[stage]++
	s.Stats.last = stage
	s.Stats.BestLine = max(s.Stats.BestLine, len(s.Line))
}

// Count counts one `event` that is not a stage of its own, such as an exact search finding a path.
func (s *State) Count(event string) {
	s.Stats.Moves[event]++
}
