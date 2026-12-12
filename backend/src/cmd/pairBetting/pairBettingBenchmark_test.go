package pairbetting

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBenchmarkRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dataset := filepath.Join(dir, "markets.jsonl")
	report := filepath.Join(dir, "report.csv")

	b := &Benchmark{
		CandMin: 2, CandMax: 5,
		OrderMin: 2, OrderMax: 10,
		Target:  1.5,
		Solvers: []string{"bf"},
		Seed:    17,
	}

	const samples = 12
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

	// Profitable instances plant a solution, so the exact solver must find one.
	profitable := 0
	for _, row := range rows[1:] {
		if row[4] != "1.5" {
			t.Fatalf("instance %s: target = %s, want 1.5", row[0], row[4])
		}
		if row[1] == "profitable" {
			profitable++
			if row[7] != "true" {
				t.Fatalf("instance %s: bruteForce missed the planted profit", row[0])
			}
		}
	}
	if profitable == 0 {
		t.Fatal("the dataset holds no profitable instance")
	}
}

func TestBenchmarkGreedyNoFalsePositives(t *testing.T) {
	dir := t.TempDir()
	dataset := filepath.Join(dir, "markets.jsonl")
	report := filepath.Join(dir, "report.csv")

	b := &Benchmark{
		CandMin: 2, CandMax: 5,
		OrderMin: 2, OrderMax: 10,
		Target:  1,
		Solvers: []string{"bf", "greedy"},
		Seed:    23,
	}

	const samples = 20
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

	// cycleGreedy is a heuristic: it may miss a profit, but never report one bruteForce doesn't find.
	for i := 1; i < len(rows); i += len(b.Solvers) {
		bfRow, cgRow := rows[i], rows[i+1]
		if bfRow[5] != "bruteForce" || cgRow[5] != "cycleGreedy" {
			t.Fatalf("instance %s: solver_type = %s, %s, want bruteForce, cycleGreedy", bfRow[0], bfRow[5], cgRow[5])
		}
		if cgRow[7] == "true" && bfRow[7] != "true" {
			t.Fatalf("instance %s: cycleGreedy reported a false positive", bfRow[0])
		}
	}
}
