package main

import (
	"backend/src/cmd/clique"
	"backend/src/cmd/hamiltonian"
	pairbetting "backend/src/cmd/pairBetting"
	"flag"
)

type Benchmarker interface {
	// Writes `samplesAmount` generated samples to `output`.
	GenerateDataset(output string, samplesAmount uint32) error
	// Runs every selected solver on each sample in `samplePath` and writes the report to `output`.
	Benchmark(output, samplePath string) error
}

// Registers a problem's flags on fs and returns its Benchmarker, which reads them once fs is parsed.
var problems = map[string]func(fs *flag.FlagSet) Benchmarker{
	"clique":      func(fs *flag.FlagSet) Benchmarker { return clique.New(fs) },
	"hamiltonian": func(fs *flag.FlagSet) Benchmarker { return hamiltonian.New(fs) },
	"pairBetting": func(fs *flag.FlagSet) Benchmarker { return pairbetting.New(fs) },
}
