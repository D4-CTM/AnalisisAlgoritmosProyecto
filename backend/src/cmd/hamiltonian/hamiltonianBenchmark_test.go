package hamiltonian

import (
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

	b := &Benchmark{VertMin: 8, VertMax: 10, DensMin: 0.1, DensMax: 0.6, Solvers: []string{"held", "brute", "branch"}, Timeout: time.Minute}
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

		if kind == "hamiltonian" && solver != "branch" && ham != "true" {
			t.Errorf("graph %s is Hamiltonian by construction but %s reported %s", id, solver, ham)
		}
	}

	for id, a := range answers {
		if a["brute"] != a["heldKarp"] {
			t.Errorf("graph %s: brute=%s heldKarp=%s", id, a["brute"], a["heldKarp"])
		}
	}
}
