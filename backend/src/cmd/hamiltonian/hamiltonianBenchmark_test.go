package hamiltonian

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Generates a small dataset, benchmarks it with every solver and checks the report.
func TestDatasetRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dataset, report := filepath.Join(dir, "data/graphs.jsonl"), filepath.Join(dir, "out/report.csv")

	b := &Benchmark{VertMin: 8, VertMax: 10, DensMin: 0.1, DensMax: 0.6, Solvers: []string{"held", "brute", "branching"}, Timeout: time.Minute}
	if err := b.GenerateDataset(dataset, 20); err != nil {
		t.Fatal(err)
	}
	if err := b.Benchmark(report, dataset); err != nil {
		t.Fatal(err)
	}

	f, err := os.Open(report)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+20*3 {
		t.Fatalf("got %d rows, want header + 60", len(rows))
	}

	// graph_id -> solver -> is_hamiltonian
	answers := map[string]map[string]string{}
	for _, r := range rows[1:] {
		id, kind, solver, ham := r[0], r[1], r[2], r[4]
		if answers[id] == nil {
			answers[id] = map[string]string{}
		}
		answers[id][solver] = ham

		if kind == "hamiltonian" && solver != "branchingSolver" && ham != "true" {
			t.Errorf("graph %s is Hamiltonian by construction but %s reported %s", id, solver, ham)
		}
	}

	for id, a := range answers {
		if a["brute"] != a["heldKarp"] {
			t.Errorf("graph %s: brute=%s heldKarp=%s", id, a["brute"], a["heldKarp"])
		}
	}
}

// The same seed writes the same dataset; another seed writes another one.
func TestSeededDataset(t *testing.T) {
	dir := t.TempDir()
	generate := func(seed uint64, name string) []byte {
		b := &Benchmark{VertMin: 8, VertMax: 14, DensMin: 0.1, DensMax: 0.5, Seed: seed}
		path := filepath.Join(dir, name)
		if err := b.GenerateDataset(path, 30); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	if !bytes.Equal(generate(7, "a.jsonl"), generate(7, "b.jsonl")) {
		t.Error("seed 7 wrote two different datasets")
	}
	if bytes.Equal(generate(7, "a.jsonl"), generate(8, "c.jsonl")) {
		t.Error("seeds 7 and 8 wrote the same dataset")
	}
}

// Writes `files` (path relative to `dir` -> content), creating their directories.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Benchmarks `samplePath` with held and brute and returns graph_id -> "graph_type is_hamiltonian".
// Fails when the two solvers disagree.
func benchmarkAnswers(t *testing.T, samplePath string) map[string]string {
	t.Helper()
	report := filepath.Join(t.TempDir(), "report.csv")
	b := &Benchmark{Solvers: []string{"held", "brute"}, Timeout: time.Minute}
	if err := b.Benchmark(report, samplePath); err != nil {
		t.Fatal(err)
	}

	f, err := os.Open(report)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	answers := map[string]string{}
	for _, r := range rows[1:] {
		got := r[1] + " " + r[4]
		if prev, ok := answers[r[0]]; ok && prev != got {
			t.Errorf("graph %s: %s and %s disagree", r[0], prev, got)
		}
		answers[r[0]] = got
	}
	return answers
}

// A directory is walked for .jsonl, .hcp and .g6 files; other files are skipped and ids get the file's path.
func TestBenchmarkDirectory(t *testing.T) {
	dir := t.TempDir()
	b := &Benchmark{VertMin: 8, VertMax: 8, DensMin: 0.5, DensMax: 0.5}
	if err := b.GenerateDataset(filepath.Join(dir, "gen.jsonl"), 2); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{
		"graphs.g6":        ">>graph6<<C~\n\nIheA@GUAo\n", // K4 and the Petersen graph
		"tsplib/path.hcp":  "TYPE : HCP\nDIMENSION : 3\nEDGE_DATA_SECTION\n1 2\n2 3\n-1\nEOF\n",
		"tsplib/notes.txt": "not a graph",
	})

	answers := benchmarkAnswers(t, dir)
	want := map[string]string{
		"graphs.g6:0":       "graph6 true",
		"graphs.g6:1":       "graph6 false",
		"tsplib/path.hcp:0": "hcp false",
	}
	for id, w := range want {
		if answers[id] != w {
			t.Errorf("graph %s: got %q, want %q", id, answers[id], w)
		}
	}
	if len(answers) != len(want)+2 || answers["gen.jsonl:0"] == "" || answers["gen.jsonl:1"] == "" {
		t.Errorf("expected the 2 generated graphs plus %v, got %v", want, answers)
	}
}

// A single file keeps plain ids, as a .jsonl dataset always had.
func TestBenchmarkGraph6File(t *testing.T) {
	path := filepath.Join(t.TempDir(), "two.g6")
	writeFiles(t, filepath.Dir(path), map[string]string{"two.g6": "C~\nIheA@GUAo\n"})

	answers := benchmarkAnswers(t, path)
	if answers["0"] != "graph6 true" || answers["1"] != "graph6 false" || len(answers) != 2 {
		t.Errorf("got %v", answers)
	}
}

func TestBenchmarkRejectsUnknownFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "graphs.txt")
	writeFiles(t, filepath.Dir(path), map[string]string{"graphs.txt": "C~\n"})

	b := &Benchmark{Solvers: []string{"brute"}}
	if err := b.Benchmark(filepath.Join(t.TempDir(), "report.csv"), path); err == nil {
		t.Fatal("expected error for a .txt dataset")
	}
}

// Generating into a downloaded graph file or a directory would overwrite it.
func TestGenerateRefusesDownloads(t *testing.T) {
	dir := t.TempDir()
	b := &Benchmark{VertMin: 8, VertMax: 8, DensMin: 0.5, DensMax: 0.5}
	for _, path := range []string{filepath.Join(dir, "a.hcp"), filepath.Join(dir, "a.g6"), dir} {
		if err := b.GenerateDataset(path, 1); err == nil {
			t.Errorf("%s: expected error", path)
		}
	}
}

// A nonHamiltonian dataset has only graphs of that type, and the exact solvers find no cycle in any of them.
func TestNonHamiltonianDataset(t *testing.T) {
	dataset := filepath.Join(t.TempDir(), "graphs.jsonl")
	b := &Benchmark{VertMin: 5, VertMax: 12, DensMin: 0.1, DensMax: 1, Strategies: []string{"nonHamiltonian"}, Seed: 3}
	if err := b.GenerateDataset(dataset, 30); err != nil {
		t.Fatal(err)
	}

	answers := benchmarkAnswers(t, dataset)
	if len(answers) != 30 {
		t.Fatalf("got %d graphs, want 30", len(answers))
	}
	for id, a := range answers {
		if a != "nonHamiltonian false" {
			t.Errorf("graph %s: got %q, want \"nonHamiltonian false\"", id, a)
		}
	}
}

// nonHamiltonian needs at least 5 vertices.
func TestNonHamiltonianRejectsSmallGraphs(t *testing.T) {
	b := &Benchmark{VertMin: 4, VertMax: 8, DensMin: 0.5, DensMax: 0.5, Strategies: []string{"random", "nonHamiltonian"}}
	if err := b.GenerateDataset(filepath.Join(t.TempDir(), "graphs.jsonl"), 1); err == nil {
		t.Fatal("expected error for 4 vertices")
	}
}
