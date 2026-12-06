// Package hamiltonian benchmarks the Hamiltonian cycle solvers: it generates random and Hamiltonian graphs into a
// JSONL dataset, runs the selected solvers on each one and writes the results as CSV.
package hamiltonian

import (
	"backend/lib/solvers"
	bp "backend/lib/solvers/hamiltonian/branchPruner"
	bf "backend/lib/solvers/hamiltonian/bruteForce"
	hk "backend/lib/solvers/hamiltonian/heldKarp"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

var CSV_HEADER = []string{"graph_id", "graph_type", "solver_type", "solver_time_ns", "is_hamiltonian"}

// Each `-solvers` name: its name in the CSV, its dispatcher and the args it takes after the graph.
// Every solver runs its dispatcher's DEFAULT_VERSION.
var solverTable = map[string]struct {
	csv   string
	get   func(version string) (solvers.SolverFunc, error)
	extra []any
}{
	"brute":  {"brute", bf.GetSolver, nil},
	"held":   {"heldKarp", hk.GetSolver, nil},
	"branch": {"branch", bp.GetSolver, []any{uint32(0), true}}, // root 0, error on disconnected graphs
}

type Benchmark struct {
	VertMin, VertMax uint32
	DensMin, DensMax float64
	Solvers          []string      // keys of solverTable
	Timeout          time.Duration // per solver run. 0 means no limit
	Seed             uint64        // seeds the dataset's generator. 0 means unseeded
}

// One line of the dataset. `data` is the graph's BitMap, as returned by `/api/graph/...?type=bitmap`.
type record struct {
	Id       uint32          `json:"id"`
	Type     string          `json:"type"` // creator strategy: random or hamiltonian
	Vertices uint32          `json:"vertices"`
	Edges    uint32          `json:"edges"`
	Data     json.RawMessage `json:"data"`
}

// Creates the file at `path` along with its missing parent directories.
func create(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	return os.Create(path)
}

// Writes `samplesAmount` bitmap graphs to `output`, one JSON record per line.
// Each graph draws its vertices from [VertMin, VertMax], its density from [DensMin, DensMax] and its strategy
// (random or hamiltonian) with a coin flip. The edges are clamped to [vertices, max]: no strategy goes below a cycle.
// With a Seed, every choice comes from it, so the same seed and flags give the same dataset.
func (b *Benchmark) GenerateDataset(output string, samplesAmount uint32) error {
	r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	if b.Seed != 0 {
		r = rand.New(rand.NewPCG(b.Seed, 0))
	}

	f, err := create(output)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w) // Encode ends each record with a newline

	for id := range samplesAmount {
		n := b.VertMin + r.Uint32N(b.VertMax-b.VertMin+1)
		maxEdges := uint64(n) * uint64(n-1) / 2
		density := b.DensMin + r.Float64()*(b.DensMax-b.DensMin)
		edges := uint32(min(max(uint64(math.Round(density*float64(maxEdges))), uint64(n)), maxEdges))

		strategy := "random"
		if r.IntN(2) == 0 {
			strategy = "hamiltonian"
		}

		build, err := creator.GetSeededCreator(strategy)
		if err != nil {
			return err
		}

		g, err := build(r, n, edges, graph.BIT_MAP)
		if err != nil {
			return fmt.Errorf("graph %d (%d vertices, %d edges): %w", id, n, edges, err)
		}

		data, err := json.Marshal(g.Data())
		if err != nil {
			return err
		}

		if err := enc.Encode(record{Id: id, Type: strategy, Vertices: n, Edges: edges, Data: data}); err != nil {
			return err
		}
	}

	if err := w.Flush(); err != nil {
		return err
	}

	return f.Close()
}

// Runs `solve` under b.Timeout.
func (b *Benchmark) run(solve solvers.SolverFunc, args []any) (bool, time.Duration, error) {
	ctx := context.Background()
	if b.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, b.Timeout)
		defer cancel()
	}

	return solvers.ExecuteSolver(ctx, solve, args...)
}

// Runs every selected solver on each graph of `samplePath` and writes one CSV row per run to `output`.
// `solver_time_ns` is in nanoseconds. Runs that fail (a timeout, a graph the solver doesn't accept) are logged and get
// no row.
func (b *Benchmark) Benchmark(output, samplePath string) error {
	in, err := os.Open(samplePath)
	if err != nil {
		return err
	}
	defer in.Close()

	solveFuncs := make([]solvers.SolverFunc, len(b.Solvers))
	for i, name := range b.Solvers {
		if solveFuncs[i], err = solverTable[name].get(""); err != nil {
			return err
		}
	}

	out, err := create(output)
	if err != nil {
		return err
	}
	defer out.Close()

	w := csv.NewWriter(out)
	if err := w.Write(CSV_HEADER); err != nil {
		return err
	}

	dec := json.NewDecoder(bufio.NewReader(in))
	graphs, failed := 0, 0
	for {
		var rec record
		if err := dec.Decode(&rec); err == io.EOF {
			break
		} else if err != nil {
			return fmt.Errorf("%s: %w", samplePath, err)
		}

		g, err := graph.ParseFromJson(bytes.NewReader(rec.Data), graph.BIT_MAP)
		if err != nil {
			return fmt.Errorf("%s graph %d: %w", samplePath, rec.Id, err)
		}

		id := strconv.FormatUint(uint64(rec.Id), 10)
		for i, name := range b.Solvers {
			s := solverTable[name]
			ok, dur, err := b.run(solveFuncs[i], append([]any{g}, s.extra...))
			if errors.Is(err, context.DeadlineExceeded) {
				err = fmt.Errorf("timed out after %v", b.Timeout)
			}
			if err != nil {
				log.Printf("graph %d (%d vertices) %s: %v", rec.Id, g.Vertices(), s.csv, err)
				failed++
				continue
			}

			row := []string{id, rec.Type, s.csv, strconv.FormatInt(dur.Nanoseconds(), 10), strconv.FormatBool(ok)}
			if err := w.Write(row); err != nil {
				return err
			}
		}

		// Flushed per graph, so an interrupted run keeps every finished row.
		w.Flush()
		if err := w.Error(); err != nil {
			return err
		}

		graphs++
		if graphs%1000 == 0 {
			log.Printf("%d graphs benchmarked", graphs)
		}
	}

	log.Printf("Done: %d graphs, %d failed runs", graphs, failed)
	return out.Close()
}
