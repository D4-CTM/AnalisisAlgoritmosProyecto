// Package hamiltonian benchmarks the Hamiltonian cycle solvers: it generates random and Hamiltonian graphs into a
// JSONL dataset, runs the selected solvers on each one and writes the results as CSV.
package hamiltonian

import (
	"backend/lib/solvers"
	bp "backend/lib/solvers/hamiltonian/branchPruner"
	bs "backend/lib/solvers/hamiltonian/branchShift"
	bf "backend/lib/solvers/hamiltonian/bruteForce"
	hk "backend/lib/solvers/hamiltonian/heldKarp"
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

var CSV_HEADER = []string{"graph_id", "graph_type", "solver_type", "solver_time_ns", "is_hamiltonian"}

// Each `-solvers` name: its name in the CSV, its dispatcher, the args it takes after the graph and the version it runs
// ("" for the dispatcher's DEFAULT_VERSION).
var solverTable = map[string]struct {
	csv     string
	get     func(version string) (solvers.SolverFunc, error)
	extra   []any
	version string
}{
	"brute":  {"brute", bf.GetSolver, nil, ""},
	"held":   {"heldKarp", hk.GetSolver, nil, ""},
	"branch": {"branch", bp.GetSolver, []any{uint32(0), true}, ""}, // root 0, error on disconnected graphs
	// branch with the stats and trace of BRANCH_PRUNE_STATS and BRANCH_PRUNE_TRACE, for tools/scripts/branchStats.sh
	"branchDebug": {"branchDebug", bp.GetSolver, []any{uint32(0), true}, "debug_v1"},
	"shift":       {"branchShift", bs.GetSolver, nil, ""},
	// shift with the stats of BRANCH_SHIFT_STATS
	"shiftDebug": {"branchShiftDebug", bs.GetSolver, nil, "debug_v1"},
	// shift with window repair
	"shift2": {"branchShiftV2", bs.GetSolver, nil, "v2"},
	// shift2 with the stats of BRANCH_SHIFT_STATS
	"shift2Debug": {"branchShiftV2Debug", bs.GetSolver, nil, "debug_v2"},
	// shift2 that first splits the graph at its 2-vertex cuts
	"shift3": {"branchShiftV3", bs.GetSolver, nil, "v3"},
	// shift3 with the stats of BRANCH_SHIFT_STATS
	"shift3Debug": {"branchShiftV3Debug", bs.GetSolver, nil, "debug_v3"},
	// shift3 on a Warnsdorff DFS tree
	"shift4": {"branchShiftV4", bs.GetSolver, nil, "v4"},
	// shift4 with the stats of BRANCH_SHIFT_STATS
	"shift4Debug": {"branchShiftV4Debug", bs.GetSolver, nil, "debug_v4"},
	// branch shift with the tree's branches merged as free lines
	"shift5": {"branchShiftV5", bs.GetSolver, nil, "v5"},
	// shift5 with the stats of BRANCH_SHIFT_STATS
	"shift5Debug": {"branchShiftV5Debug", bs.GetSolver, nil, "debug_v5"},
	// shift5 on the graph left after deleting the edges no cycle can use
	"shift6": {"branchShiftV6", bs.GetSolver, nil, "v6"},
	// shift6 with the stats of BRANCH_SHIFT_STATS
	"shift6Debug": {"branchShiftV6Debug", bs.GetSolver, nil, "debug_v6"},
	// the simplified branch shift: shift6 with no exact search, all polynomial
	"shift8": {"branchShiftV8", bs.GetSolver, nil, "v8"},
	// shift8 with the stats of BRANCH_SHIFT_STATS
	"shift8Debug": {"branchShiftV8Debug", bs.GetSolver, nil, "debug_v8"},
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
// Fails on a .hcp or .g6 `output` and on a directory, which hold downloaded graphs only Benchmark reads.
func (b *Benchmark) GenerateDataset(output string, samplesAmount uint32) error {
	info, err := os.Stat(output)
	if ext := filepath.Ext(output); ext == ".hcp" || ext == ".g6" || (err == nil && info.IsDir()) {
		return fmt.Errorf("Generating would overwrite %s. Use -graphs 0 to benchmark it", output)
	}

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

// Reads every graph of one dataset file from `r` and calls `visit` with its id within the file, its type and the graph.
type graphReader func(r io.Reader, visit func(id, kind string, g graph.Graph) error) error

// The dataset files Benchmark reads, by extension. Other files in a dataset directory are skipped.
var graphReaders = map[string]graphReader{
	".jsonl": readJsonl,
	".hcp":   readHcp,
	".g6":    readGraph6,
}

// Reads the records written by GenerateDataset. The id and type are the record's.
func readJsonl(r io.Reader, visit func(id, kind string, g graph.Graph) error) error {
	dec := json.NewDecoder(bufio.NewReader(r))
	for {
		var rec record
		if err := dec.Decode(&rec); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}

		g, err := graph.ParseFromJson(bytes.NewReader(rec.Data), graph.BIT_MAP)
		if err != nil {
			return fmt.Errorf("graph %d: %w", rec.Id, err)
		}

		if err := visit(strconv.FormatUint(uint64(rec.Id), 10), rec.Type, g); err != nil {
			return err
		}
	}
}

// Reads a TSPLIB HCP file: a single graph with id 0 and type "hcp".
// Function created by claude
func readHcp(r io.Reader, visit func(id, kind string, g graph.Graph) error) error {
	g, err := decoders.Hcp(r, graph.BIT_MAP)
	if err != nil {
		return err
	}

	return visit("0", "hcp", g)
}

// Reads a graph6 file: one graph per non-blank line, numbered from 0, with type "graph6".
// Function created by claude
func readGraph6(r io.Reader, visit func(id, kind string, g graph.Graph) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, math.MaxInt32) // a line holds a whole graph: ~n²/12 bytes
	id := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}

		g, err := decoders.Graph6(strings.NewReader(line), graph.BIT_MAP)
		if err != nil {
			return fmt.Errorf("graph %d: %w", id, err)
		}

		if err := visit(strconv.Itoa(id), "graph6", g); err != nil {
			return err
		}
		id++
	}

	return sc.Err()
}

// Returns the dataset files of `samplePath` with the prefix of their graph ids.
// A file is returned as is, with no prefix. A directory is walked recursively for the extensions in graphReaders,
// and every id gets its file's path relative to the directory, e.g. `fhcp/graph1.hcp:0`, so ids stay unique.
// Function created by claude
func datasetFiles(samplePath string) (files, prefixes []string, err error) {
	info, err := os.Stat(samplePath)
	if err != nil {
		return nil, nil, err
	}

	if !info.IsDir() {
		if _, ok := graphReaders[filepath.Ext(samplePath)]; !ok {
			return nil, nil, fmt.Errorf("Invalid dataset %q. Expected: a .jsonl, .hcp or .g6 file, or a directory", samplePath)
		}
		return []string{samplePath}, []string{""}, nil
	}

	err = filepath.WalkDir(samplePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if _, ok := graphReaders[filepath.Ext(path)]; !ok {
			return nil
		}

		rel, err := filepath.Rel(samplePath, path)
		if err != nil {
			return err
		}
		files, prefixes = append(files, path), append(prefixes, filepath.ToSlash(rel)+":")
		return nil
	})

	return files, prefixes, err
}

// Runs every selected solver on each graph of `samplePath` and writes one CSV row per run to `output`.
// `samplePath` is a .jsonl dataset, a .hcp or .g6 file, or a directory holding any of them (see datasetFiles).
// `solver_time_ns` is in nanoseconds. Runs that fail (a timeout, a graph the solver doesn't accept) are logged and get
// no row. A file that can't be read or decoded stops the run.
func (b *Benchmark) Benchmark(output, samplePath string) error {
	files, prefixes, err := datasetFiles(samplePath)
	if err != nil {
		return err
	}

	solveFuncs := make([]solvers.SolverFunc, len(b.Solvers))
	for i, name := range b.Solvers {
		if solveFuncs[i], err = solverTable[name].get(solverTable[name].version); err != nil {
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

	graphs, failed := 0, 0
	visit := func(id, kind string, g graph.Graph) error {
		for i, name := range b.Solvers {
			s := solverTable[name]
			ok, dur, err := b.run(solveFuncs[i], append([]any{g}, s.extra...))
			if errors.Is(err, context.DeadlineExceeded) {
				err = fmt.Errorf("timed out after %v", b.Timeout)
			}
			if err != nil {
				log.Printf("graph %s (%d vertices) %s: %v", id, g.Vertices(), s.csv, err)
				failed++
				continue
			}

			row := []string{id, kind, s.csv, strconv.FormatInt(dur.Nanoseconds(), 10), strconv.FormatBool(ok)}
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
		return nil
	}

	for i, path := range files {
		in, err := os.Open(path)
		if err != nil {
			return err
		}

		err = graphReaders[filepath.Ext(path)](in, func(id, kind string, g graph.Graph) error {
			return visit(prefixes[i]+id, kind, g)
		})
		in.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}

	log.Printf("Done: %d graphs, %d failed runs", graphs, failed)
	return out.Close()
}
