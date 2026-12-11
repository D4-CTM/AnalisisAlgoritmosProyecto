// Package clique benchmarks the k-clique solvers: it generates random and planted-clique graphs into a
// JSONL dataset, runs the selected solvers on each one and writes the results as CSV.
package clique

import (
	"backend/lib/solvers"
	bk "backend/lib/solvers/clique/bronKerbosch"
	cs "backend/lib/solvers/clique/coreSwap"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/decoders"
	"backend/lib/structures/graphs/graph"
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var CSV_HEADER = []string{"graph_id", "graph_type", "k", "solver_type", "solver_time_ns", "has_clique"}

var solverTable = map[string]struct {
	csv     string
	get     func(version string) (solvers.SolverFunc, error)
	version string
}{
	"bk":            {"bronKerbosch", bk.GetSolver, "v1"},
	"bk2":           {"bronKerboschV2", bk.GetSolver, "v2"},
	"coreSwap":      {"coreSwap", cs.GetSolver, "v1"},
	"coreSwapDebug": {"coreSwapDebug", cs.GetSolver, "debug_v1"},
}

type Benchmark struct {
	VertMin, VertMax uint32
	DensMin, DensMax float64
	K                uint32
	Solvers          []string      // keys of solverTable
	Timeout          time.Duration // per solver run. 0 means no limit
	Seed             uint64        // seeds the dataset's generator. 0 means unseeded
}

type record struct {
	Id       uint32          `json:"id"`
	Type     string          `json:"type"` // random or clique
	Vertices uint32          `json:"vertices"`
	Edges    uint32          `json:"edges"`
	Data     json.RawMessage `json:"data"`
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

func isDownloadedExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".hcp" || ext == ".g6"
}

// Writes `samplesAmount` generated graphs to `output` as JSONL bitmaps.
// Half are random connected graphs and half are planted k-clique graphs.
func (b *Benchmark) GenerateDataset(output string, samplesAmount uint32) error {
	if isDownloadedExt(output) {
		return fmt.Errorf("Refusing to overwrite downloaded graph file %q: use -graphs 0 to benchmark it", output)
	}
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
		verts := b.VertMin
		if b.VertMax > b.VertMin {
			verts += rng.Uint32N(b.VertMax - b.VertMin + 1)
		}

		dens := b.DensMin
		if b.DensMax > b.DensMin {
			dens += rng.Float64() * (b.DensMax - b.DensMin)
		}

		maxEdges := uint64(verts) * uint64(verts-1) / 2
		edges := uint32(math.Round(dens * float64(maxEdges)))
		if edges > uint32(maxEdges) {
			edges = uint32(maxEdges)
		}

		var (
			strategy string
			g        graph.Graph
			gErr     error
		)

		if rng.IntN(2) == 0 && b.K <= verts {
			strategy = "clique"
			cliqueEdges := b.K * (b.K - 1) / 2
			if edges < cliqueEdges {
				edges = cliqueEdges
			}
			g, gErr = creator.CliqueWith(rng, verts, edges, b.K, graph.BIT_MAP)
		} else {
			strategy = "random"
			if edges < verts {
				edges = verts
			}
			g, gErr = creator.RandomWith(rng, verts, edges, graph.BIT_MAP)
		}

		if gErr != nil {
			return fmt.Errorf("graph %d: %w", i, gErr)
		}

		raw, err := json.Marshal(g.Data())
		if err != nil {
			return err
		}

		if err := enc.Encode(record{
			Id:       i,
			Type:     strategy,
			Vertices: verts,
			Edges:    edges,
			Data:     raw,
		}); err != nil {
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

func (sr *sampleRunner) runOne(id, graphType string, g graph.Graph) {
	kStr := strconv.FormatUint(uint64(sr.b.K), 10)
	for _, name := range sr.b.Solvers {
		entry := solverTable[name]
		ctx := context.Background()
		var cancel context.CancelFunc
		if sr.b.Timeout > 0 {
			ctx, cancel = context.WithTimeout(ctx, sr.b.Timeout)
		}

		ok, dur, err := solvers.ExecuteSolver(ctx, sr.solves[name], g, sr.b.K)
		if cancel != nil {
			cancel()
		}

		if err != nil {
			log.Printf("graph %s (%s) solver %s failed: %v", id, graphType, entry.csv, err)
			continue
		}

		if err := sr.w.Write([]string{
			id,
			graphType,
			kStr,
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

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".hcp":
		g, err := decoders.Hcp(f, graph.BIT_MAP)
		if err != nil {
			return fmt.Errorf("decode %s: %w", path, err)
		}
		sr.runOne(prefix+"0", "hcp", g)
		return nil

	case ".g6":
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
		var idx uint32
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			g, err := decoders.Graph6(strings.NewReader(line), graph.BIT_MAP)
			if err != nil {
				return fmt.Errorf("decode %s line %d: %w", path, idx, err)
			}
			sr.runOne(prefix+strconv.FormatUint(uint64(idx), 10), "graph6", g)
			idx++
		}
		return scanner.Err()

	default:
		dec := json.NewDecoder(f)
		for {
			var rec record
			if err := dec.Decode(&rec); err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}

			g, err := graph.ParseFromJson(bytes.NewReader(rec.Data), graph.BIT_MAP)
			if err != nil {
				return fmt.Errorf("parse graph %d in %s: %w", rec.Id, path, err)
			}
			sr.runOne(prefix+strconv.FormatUint(uint64(rec.Id), 10), rec.Type, g)
		}
	}
}

// Runs every selected solver on each sample in `samplePath` and writes the report to `output`.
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
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".jsonl" && ext != ".hcp" && ext != ".g6" {
			return nil
		}
		rel, err := filepath.Rel(samplePath, path)
		if err != nil {
			rel = path
		}
		return sr.runFile(path, filepath.ToSlash(rel)+":")
	})
}
