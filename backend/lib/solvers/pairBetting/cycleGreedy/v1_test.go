package cyclegreedy

import (
	bf "backend/lib/solvers/pairBetting/bruteForce"
	pb "backend/lib/structures/pairBets"
	"context"
	"math/rand/v2"
	"slices"
	"testing"
)

// The worked example: the cycle {0, 1, 2} guarantees 0.25 and the pair {0, 3} guarantees 0.05.
var example = pb.Instance{Candidates: 3, Orders: []pb.Order{
	{First: 0, Second: 1, Price: 0.75, Quantity: 1},
	{First: 1, Second: 2, Price: 0.75, Quantity: 1},
	{First: 2, Second: 0, Price: 0.75, Quantity: 1},
	{First: 1, Second: 0, Price: 0.30, Quantity: 1},
}}

func TestCycleProfit(t *testing.T) {
	pair := pb.Instance{Candidates: 2, Orders: []pb.Order{
		{First: 0, Second: 1, Price: 0.75, Quantity: 2},
		{First: 1, Second: 0, Price: 0.75, Quantity: 2},
	}}
	uneven := pb.Instance{Candidates: 2, Orders: []pb.Order{
		{First: 0, Second: 1, Price: 0.5, Quantity: 3},
		{First: 1, Second: 0, Price: 0.5, Quantity: 1},
	}}

	cases := []struct {
		name   string
		inst   pb.Instance
		orders []uint32
		want   float64
	}{
		{"opposite pair", pair, []uint32{0, 1}, 1},
		{"uneven pair", uneven, []uint32{0, 1}, -1},
		{"example triangle", example, []uint32{0, 1, 2}, 0.25},
		{"example pair", example, []uint32{0, 3}, 0.05},
	}
	for _, tc := range cases {
		if got := cycleProfit(tc.inst, tc.orders); got < tc.want-EPSILON || got > tc.want+EPSILON {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSolverKnownMarkets(t *testing.T) {
	cases := []struct {
		name   string
		inst   pb.Instance
		target float64
		want   bool
		picked []uint32
	}{
		{"example reaches 0.25", example, 0.25, true, []uint32{0, 1, 2}},
		{"example misses 0.3", example, 0.3, false, nil},
		{"no cycle", pb.Instance{Candidates: 3, Orders: []pb.Order{
			{First: 0, Second: 1, Price: 1, Quantity: 5},
			{First: 1, Second: 2, Price: 1, Quantity: 5},
		}}, 0.1, false, nil},
		{"two disjoint pairs add up", pb.Instance{Candidates: 2, Orders: []pb.Order{
			{First: 0, Second: 1, Price: 0.75, Quantity: 1},
			{First: 1, Second: 0, Price: 0.75, Quantity: 1},
			{First: 0, Second: 1, Price: 0.75, Quantity: 1},
			{First: 1, Second: 0, Price: 0.75, Quantity: 1},
		}}, 1, true, []uint32{0, 1, 2, 3}},
	}

	for _, tc := range cases {
		var picked []uint32
		got, err := SolverV1(context.Background(), tc.inst, tc.target, &picked)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
		if got && !slices.Equal(picked, tc.picked) {
			t.Errorf("%s: picked %v, want %v", tc.name, picked, tc.picked)
		}
	}
}

// Returns `inst` with only the orders in `picked`.
func subInstance(inst pb.Instance, picked []uint32) pb.Instance {
	sub := pb.Instance{Candidates: inst.Candidates}
	for _, i := range picked {
		sub.Orders = append(sub.Orders, inst.Orders[i])
	}
	return sub
}

// Against brute force: never true when brute force says false, and the accepted orders alone reach the target.
func TestSolverNoFalsePositives(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 11))
	for trial := range 300 {
		candidates := 2 + rng.Uint32N(4)
		orders := 2 + rng.Uint32N(10)
		target := float64(1+rng.IntN(8)) / 4

		inst, err := pb.RandomWith(rng, candidates, orders)
		if trial%2 == 0 {
			inst, err = pb.ProfitableWith(rng, candidates, orders, target)
		}
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}

		var picked []uint32
		got, err := SolverV1(context.Background(), inst, target, &picked)
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if !got {
			continue
		}

		exact, err := bf.SolverV1(context.Background(), inst, target, nil)
		if err != nil || !exact {
			t.Fatalf("trial %d: cycleGreedy said true, bruteForce (%v, %v) on %+v", trial, exact, err, inst)
		}
		if ok, err := bf.SolverV1(context.Background(), subInstance(inst, picked), target, nil); err != nil || !ok {
			t.Fatalf("trial %d: picked %v doesn't reach %v on %+v", trial, picked, target, inst)
		}
	}
}

// With at most 3 candidates, Profitable plants a cycle of 2 or 3 bets, which the greedy pass always finds:
// the first cycle it takes is at least as profitable as the planted one.
func TestSolverFindsPlantedSmallCycles(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 5))
	for trial := range 200 {
		candidates := 2 + rng.Uint32N(2)
		orders := 2 + rng.Uint32N(12)
		target := float64(1+rng.IntN(8)) / 4

		inst, err := pb.ProfitableWith(rng, candidates, orders, target)
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		got, err := SolverV1(context.Background(), inst, target, nil)
		if err != nil || !got {
			t.Fatalf("trial %d: got (%v, %v), want (true, nil) on %+v", trial, got, err, inst)
		}
	}
}

func TestSolverNilOutput(t *testing.T) {
	got, err := SolverV1(context.Background(), example, 0.25, nil)
	if err != nil || !got {
		t.Fatalf("got (%v, %v), want (true, nil)", got, err)
	}
}

func TestSolverErrors(t *testing.T) {
	ok := pb.Order{First: 0, Second: 1, Price: 0.5, Quantity: 1}
	cases := []struct {
		name   string
		inst   pb.Instance
		target float64
	}{
		{"one candidate", pb.Instance{Candidates: 1}, 0.1},
		{"unknown candidate", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 0, Second: 2, Price: 0.5, Quantity: 1}}}, 0.1},
		{"same candidate", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 1, Second: 1, Price: 0.5, Quantity: 1}}}, 0.1},
		{"price above 1", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 0, Second: 1, Price: 1.5, Quantity: 1}}}, 0.1},
		{"zero quantity", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 0, Second: 1, Price: 0.5}}}, 0.1},
		{"zero target", pb.Instance{Candidates: 2, Orders: []pb.Order{ok}}, 0},
		{"negative target", pb.Instance{Candidates: 2, Orders: []pb.Order{ok}}, -1},
	}

	for _, tc := range cases {
		if _, err := SolverV1(context.Background(), tc.inst, tc.target, nil); err == nil {
			t.Errorf("%s: expected an error", tc.name)
		}
	}
}

func TestGetSolverAndDispatcher(t *testing.T) {
	for _, v := range []string{"", "v1"} {
		solve, err := GetSolver(v)
		if err != nil {
			t.Fatalf("GetSolver(%q): %v", v, err)
		}

		var picked []uint32
		got, err := solve(context.Background(), example, 0.25, &picked)
		if err != nil || !got || !slices.Equal(picked, []uint32{0, 1, 2}) {
			t.Errorf("GetSolver(%q): got (%v, %v, %v), want (true, nil, [0 1 2])", v, got, err, picked)
		}

		if _, err := solve(context.Background(), example); err == nil {
			t.Errorf("GetSolver(%q): expected an error without target", v)
		}
	}

	if _, err := GetSolver("v9"); err == nil {
		t.Error("GetSolver(\"v9\"): expected an error")
	}
}

func TestSolverCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := SolverV1(ctx, example, 0.1, nil); err != context.Canceled {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
