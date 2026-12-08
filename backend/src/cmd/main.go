// Benchmark CLI: generates a dataset for an NP problem and reports how its solvers do on it.
//
//	make run cmd ARGS="-problem hamiltonian -vert-range 8-14 -density 0.1-0.5 -graphs 500 -timeout-on 10s"
//
// Run with -h to see the flags of the selected problem.
package main

import (
	"flag"
	"log"
	"math"
	"os"
	"runtime/pprof"
)

func main() {
	args := os.Args[1:]
	problem := problemOf(args)

	newBenchmarker, ok := problems[problem]
	if !ok {
		log.Fatalf("Unknown problem %q", problem)
	}

	fs := flag.NewFlagSet("benchmark", flag.ExitOnError)
	base := registerBase(fs, problem)
	bench := newBenchmarker(fs)
	fs.Parse(args)

	if base.samples > math.MaxUint32 {
		log.Fatalf("-graphs must be at most %d", uint32(math.MaxUint32))
	}

	if base.samples > 0 {
		log.Printf("Generating %d samples into %s", base.samples, base.dataset)
		if err := bench.GenerateDataset(base.dataset, uint32(base.samples)); err != nil {
			log.Fatal(err)
		}
	}

	if base.profile != "" {
		f, err := os.Create(base.profile)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal(err)
		}
		defer pprof.StopCPUProfile()
	}

	log.Printf("Benchmarking %s into %s", base.dataset, base.csv)
	if err := bench.Benchmark(base.csv, base.dataset); err != nil {
		pprof.StopCPUProfile()
		log.Fatal(err)
	}
}
