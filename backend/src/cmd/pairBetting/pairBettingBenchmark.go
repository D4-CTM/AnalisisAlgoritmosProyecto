// Package pairbetting benchmarks the pair betting solvers: it generates random and planted-profit markets into a
// JSONL dataset, runs the selected solvers on each one and writes the results as CSV.
package pairbetting

import (
	"backend/lib/solvers"
	bf "backend/lib/solvers/pairBetting/bruteForce"
	cg "backend/lib/solvers/pairBetting/cycleGreedy"
	pb "backend/lib/structures/pairBets"
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var CSV_HEADER = []string{"instance_id", "instance_type", "candidates", "orders", "target", "solver_type", "solver_time_ns", "has_profit"}

var solverTable = map[string]struct {
	csv     string
	get     func(version string) (solvers.SolverFunc, error)
	version string
}{
	"bf":     {"bruteForce", bf.GetSolver, "v1"},
	"greedy": {"cycleGreedy", cg.GetSolver, "v1"},
}

type Benchmark struct {
	CandMin, CandMax   uint32
	OrderMin, OrderMax uint32
	Target             float64       // minimum risk-free profit, stored in every generated record
	Solvers            []string      // keys of solverTable
	Timeout            time.Duration // per solver run. 0 means no limit
	Seed               uint64        // seeds the dataset's generator. 0 means unseeded
}

type record struct {
	Id       uint32      `json:"id"`
	Type     string      `json:"type"` // random or profitable
	Target   float64     `json:"target"`
	Instance pb.Instance `json:"instance"`
}

func create(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	return os.Create(path)
}

func newRng(seed uint64) *rand.Rand {
	if seed == 0 {
		return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// Draws a value in [`lo`, `hi`] from `rng`.
func between(rng *rand.Rand, lo, hi uint32) uint32 {
	if hi > lo {
		return lo + rng.Uint32N(hi-lo+1)
	}
	return lo
}

// Writes `samplesAmount` generated markets to `output` as JSONL.
// Half are random markets and half have a planted subset of orders with a profit of at least the target.
func (b *Benchmark) GenerateDataset(output string, samplesAmount uint32) error {
	if info, err := os.Stat(output); err == nil && info.IsDir() {
		return fmt.Errorf("Refusing to overwrite directory %q: use -graphs 0 to benchmark it", output)
	}

	f, err := create(output)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	rng := newRng(b.Seed)
	enc := json.NewEncoder(w)

	for i := range samplesAmount {
		candidates := between(rng, b.CandMin, b.CandMax)
		orders := between(rng, b.OrderMin, b.OrderMax)

		var (
			strategy string
			inst     pb.Instance
			iErr     error
		)

		if rng.IntN(2) == 0 {
			strategy = "profitable"
			inst, iErr = pb.ProfitableWith(rng, candidates, orders, b.Target)
		} else {
			strategy = "random"
			inst, iErr = pb.RandomWith(rng, candidates, orders)
		}

		if iErr != nil {
			return fmt.Errorf("instance %d: %w", i, iErr)
		}

		if err := enc.Encode(record{Id: i, Type: strategy, Target: b.Target, Instance: inst}); err != nil {
			return err
		}
	}

	return w.Flush()
}

type sampleRunner struct {
	b      *Benchmark
	w      *csv.Writer
	solves map[string]solvers.SolverFunc
}

func (sr *sampleRunner) runOne(id string, rec record) {
	candidates := strconv.FormatUint(uint64(rec.Instance.Candidates), 10)
	orders := strconv.Itoa(len(rec.Instance.Orders))
	target := strconv.FormatFloat(rec.Target, 'g', -1, 64)

	for _, name := range sr.b.Solvers {
		entry := solverTable[name]
		ctx := context.Background()
		var cancel context.CancelFunc
		if sr.b.Timeout > 0 {
			ctx, cancel = context.WithTimeout(ctx, sr.b.Timeout)
		}

		ok, dur, err := solvers.ExecuteSolver(ctx, sr.solves[name], rec.Instance, rec.Target)
		if cancel != nil {
			cancel()
		}

		if err != nil {
			log.Printf("instance %s (%s) solver %s failed: %v", id, rec.Type, entry.csv, err)
			continue
		}

		if err := sr.w.Write([]string{
			id,
			rec.Type,
			candidates,
			orders,
			target,
			entry.csv,
			strconv.FormatInt(dur.Nanoseconds(), 10),
			strconv.FormatBool(ok),
		}); err != nil {
			log.Printf("csv write error: %v", err)
		}
	}
	sr.w.Flush()
}

func (sr *sampleRunner) runFile(path, prefix string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	for {
		var rec record
		if err := dec.Decode(&rec); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("decode %s: %w", path, err)
		}
		sr.runOne(prefix+strconv.FormatUint(uint64(rec.Id), 10), rec)
	}
}

// Runs every selected solver on each sample in `samplePath`, a JSONL file or a directory of them, and writes the
// report to `output`. Each sample is solved with the target stored in its record.
func (b *Benchmark) Benchmark(output, samplePath string) error {
	solves := make(map[string]solvers.SolverFunc, len(b.Solvers))
	for _, name := range b.Solvers {
		entry := solverTable[name]
		fn, err := entry.get(entry.version)
		if err != nil {
			return err
		}
		solves[name] = fn
	}

	outFile, err := create(output)
	if err != nil {
		return err
	}
	defer outFile.Close()

	w := csv.NewWriter(outFile)
	if err := w.Write(CSV_HEADER); err != nil {
		return err
	}
	w.Flush()

	sr := &sampleRunner{b: b, w: w, solves: solves}

	info, err := os.Stat(samplePath)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return sr.runFile(samplePath, "")
	}

	return filepath.WalkDir(samplePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.ToLower(filepath.Ext(path)) != ".jsonl" {
			return nil
		}
		rel, err := filepath.Rel(samplePath, path)
		if err != nil {
			rel = path
		}
		return sr.runFile(path, filepath.ToSlash(rel)+":")
	})
}
