package clique

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBenchmarkRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dataset := filepath.Join(dir, "graphs.jsonl")
	report := filepath.Join(dir, "report.csv")

	b := &Benchmark{
		VertMin: 10,
		VertMax: 14,
		DensMin: 0.3,
		DensMax: 0.6,
		K:       4,
		Solvers: []string{"bk", "bk2", "coreSwap"},
		Seed:    17,
	}

	const samples = 6
	if err := b.GenerateDataset(dataset, samples); err != nil {
		t.Fatalf("GenerateDataset: %v", err)
	}

	if err := b.Benchmark(report, dataset); err != nil {
		t.Fatalf("Benchmark: %v", err)
	}

	f, err := os.Open(report)
	if err != nil {
		t.Fatalf("open report: %v", err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}

	wantRows := 1 + samples*len(b.Solvers)
	if len(rows) != wantRows {
		t.Fatalf("row count = %d, want %d", len(rows), wantRows)
	}
	if !slices.Equal(rows[0], CSV_HEADER) {
		t.Fatalf("header = %v, want %v", rows[0], CSV_HEADER)
	}

	// Verify exact solvers agree on every graph and coreSwap has zero false positives.
	for i := 1; i < len(rows); i += len(b.Solvers) {
		bkAns := rows[i][5]
		bk2Ans := rows[i+1][5]
		csAns := rows[i+2][5]
		if bkAns != bk2Ans {
			t.Fatalf("graph %s: bronKerbosch=%s != bronKerboschV2=%s", rows[i][0], bkAns, bk2Ans)
		}
		if csAns == "true" && bkAns != "true" {
			t.Fatalf("graph %s: coreSwap reported false positive", rows[i][0])
		}
	}
}
