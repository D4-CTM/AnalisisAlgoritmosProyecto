package main

import (
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Problem used when `-problem` isn't given.
const DEFAULT_PROBLEM = "hamiltonian"

// Flags every problem shares. The problem's own flags are registered by its package (e.g. hamiltonian.New).
type baseFlags struct {
	problem string
	samples uint   // graphs to generate. 0 skips generation and benchmarks the existing dataset
	dataset string // JSONL file the samples are written to and read from. The problem may also read other files or a directory
	csv     string // CSV report
	profile string // CPU profile of the whole run. Empty: none
}

// Finds `-problem`'s value before the full parse, so only that problem's flags are registered.
// Accepts `-problem x`, `-problem=x` and the `--` forms. Returns DEFAULT_PROBLEM when it's missing.
func problemOf(args []string) string {
	for i, arg := range args {
		name, value, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if !strings.HasPrefix(arg, "-") || name != "problem" {
			continue
		}

		if hasValue {
			return value
		}
		if i+1 < len(args) {
			return args[i+1]
		}
	}

	return DEFAULT_PROBLEM
}

func registerBase(fs *flag.FlagSet, problem string) *baseFlags {
	names := strings.Join(slices.Sorted(maps.Keys(problems)), ", ")
	csvDefault := fmt.Sprintf("benchmark/%s-%s.csv", problem, time.Now().Format("20060102-150405"))

	b := &baseFlags{}
	fs.StringVar(&b.problem, "problem", problem, "NP problem to benchmark: "+names)
	fs.UintVar(&b.samples, "graphs", 100, "graphs to generate. 0 skips generation and benchmarks the existing -graph-output")
	fs.StringVar(&b.dataset, "graph-output", "benchmark/data/graphs.jsonl", "JSONL dataset the graphs are written to and read from. With -graphs 0 it may also be a .hcp or .g6 file, or a directory of .jsonl, .hcp and .g6 files")
	fs.StringVar(&b.csv, "csv-output", csvDefault, "CSV report")
	fs.StringVar(&b.profile, "cpu-profile", "", "write a CPU profile of the run to this file (read it with go tool pprof)")

	return b
}
