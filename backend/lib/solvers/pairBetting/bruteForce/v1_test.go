package bruteforce

import (
	pb "backend/lib/structures/pairBets"
	"context"
	"math/rand/v2"
	"testing"
)

// Calls `visit` with the finishing position of every candidate, once per permutation of `n` candidates.
func eachPosition(n uint32, visit func(pos []uint32)) {
	perm := make([]uint32, n)
	for i := range perm {
		perm[i] = uint32(i)
	}
	pos := make([]uint32, n)
	var rec func(k int)
	rec = func(k int) {
		if k == len(perm) {
			for p, c := range perm {
				pos[c] = uint32(p)
			}
			visit(pos)
			return
		}
		for i := k; i < len(perm); i++ {
			perm[k], perm[i] = perm[i], perm[k]
			rec(k + 1)
			perm[k], perm[i] = perm[i], perm[k]
		}
	}
	rec(0)
}

// Returns revenue minus the worst payout of accepting `picked`, computed straight from positions.
func guaranteedProfit(inst pb.Instance, picked []uint32) float64 {
	var revenue, worst float64
	for _, i := range picked {
		revenue += inst.Orders[i].Price * float64(inst.Orders[i].Quantity)
	}
	eachPosition(inst.Candidates, func(pos []uint32) {
		var pay float64
		for _, i := range picked {
			if o := inst.Orders[i]; pos[o.First] < pos[o.Second] {
				pay += float64(o.Quantity)
			}
		}
		worst = max(worst, pay)
	})
	return revenue - worst
}

// Reference answer: tries every subset of orders against every permutation.
func naiveSolve(inst pb.Instance, target float64) bool {
	m := len(inst.Orders)
	for sub := 1; sub < 1<<m; sub++ {
		var picked []uint32
		for i := range m {
			if sub>>i&1 == 1 {
				picked = append(picked, uint32(i))
			}
		}
		if guaranteedProfit(inst, picked) >= target-EPSILON {
			return true
		}
	}
	return false
}

func TestSolverKnownMarkets(t *testing.T) {
	cycle := func(price float64) pb.Instance {
		return pb.Instance{Candidates: 3, Orders: []pb.Order{
			{First: 0, Second: 1, Price: price, Quantity: 1},
			{First: 1, Second: 2, Price: price, Quantity: 1},
			{First: 2, Second: 0, Price: price, Quantity: 1},
		}}
	}

	cases := []struct {
		name   string
		inst   pb.Instance
		target float64
		want   bool
	}{
		{"cycle 0.75 covers payout 2", cycle(0.75), 0.25, true},
		{"cycle 0.75 below target", cycle(0.75), 0.3, false},
		{"cycle 0.6 never risk free", cycle(0.6), 0.01, false},
		{"opposite pair", pb.Instance{Candidates: 2, Orders: []pb.Order{
			{First: 0, Second: 1, Price: 0.625, Quantity: 1},
			{First: 1, Second: 0, Price: 0.625, Quantity: 1},
		}}, 0.25, true},
		{"opposite pair too cheap", pb.Instance{Candidates: 2, Orders: []pb.Order{
			{First: 0, Second: 1, Price: 0.5, Quantity: 1},
			{First: 1, Second: 0, Price: 0.25, Quantity: 1},
		}}, 0.01, false},
		{"quantities must match", pb.Instance{Candidates: 2, Orders: []pb.Order{
			{First: 0, Second: 1, Price: 0.75, Quantity: 3},
			{First: 1, Second: 0, Price: 0.75, Quantity: 1},
		}}, 0.01, false},
		{"one order alone pays nothing risk free", pb.Instance{Candidates: 4, Orders: []pb.Order{
			{First: 0, Second: 3, Price: 0.875, Quantity: 2},
		}}, 0.01, false},
		{"no orders", pb.Instance{Candidates: 3}, 0.01, false},
		{"profitable pair hidden among losers", pb.Instance{Candidates: 4, Orders: []pb.Order{
			{First: 0, Second: 1, Price: 0.125, Quantity: 1},
			{First: 2, Second: 3, Price: 0.75, Quantity: 1},
			{First: 1, Second: 2, Price: 0.125, Quantity: 1},
			{First: 3, Second: 2, Price: 0.5, Quantity: 1},
		}}, 0.25, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var picked []uint32
			got, err := SolverV1(context.Background(), tc.inst, tc.target, &picked)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			if got {
				if p := guaranteedProfit(tc.inst, picked); p < tc.target-EPSILON {
					t.Errorf("accepted %v guarantees %v, want >= %v", picked, p, tc.target)
				}
			}
		})
	}
}

func TestSolverMatchesNaiveOnRandomMarkets(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 7))
	for trial := range 200 {
		n := 2 + rng.Uint32N(4)
		m := rng.IntN(8)
		inst := pb.Instance{Candidates: n}
		for range m {
			a := rng.Uint32N(n)
			b := (a + 1 + rng.Uint32N(n-1)) % n
			inst.Orders = append(inst.Orders, pb.Order{
				First:    a,
				Second:   b,
				Price:    float64(rng.IntN(9)) / 8,
				Quantity: 1 + rng.Uint32N(3),
			})
		}
		target := float64(1+rng.IntN(4)) / 8

		var picked []uint32
		got, err := SolverV1(context.Background(), inst, target, &picked)
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if want := naiveSolve(inst, target); got != want {
			t.Fatalf("trial %d: got %v, want %v (inst=%+v target=%v)", trial, got, want, inst, target)
		}
		if got {
			if p := guaranteedProfit(inst, picked); p < target-EPSILON {
				t.Fatalf("trial %d: accepted %v guarantees %v, want >= %v", trial, picked, p, target)
			}
		}
	}
}

func TestSolverNilOutput(t *testing.T) {
	inst := pb.Instance{Candidates: 2, Orders: []pb.Order{
		{First: 0, Second: 1, Price: 0.75, Quantity: 1},
		{First: 1, Second: 0, Price: 0.75, Quantity: 1},
	}}
	got, err := SolverV1(context.Background(), inst, 0.5, nil)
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
		{"too many candidates", pb.Instance{Candidates: MAX_CANDIDATES + 1}, 0.1},
		{"unknown candidate", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 0, Second: 2, Price: 0.5, Quantity: 1}}}, 0.1},
		{"same candidate", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 1, Second: 1, Price: 0.5, Quantity: 1}}}, 0.1},
		{"price above 1", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 0, Second: 1, Price: 1.5, Quantity: 1}}}, 0.1},
		{"negative price", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 0, Second: 1, Price: -0.1, Quantity: 1}}}, 0.1},
		{"zero quantity", pb.Instance{Candidates: 2, Orders: []pb.Order{{First: 0, Second: 1, Price: 0.5}}}, 0.1},
		{"too many orders", pb.Instance{Candidates: 2, Orders: make([]pb.Order, MAX_ORDERS+1)}, 0.1},
		{"zero target", pb.Instance{Candidates: 2, Orders: []pb.Order{ok}}, 0},
		{"negative target", pb.Instance{Candidates: 2, Orders: []pb.Order{ok}}, -1},
	}
	for i := range cases[7].inst.Orders {
		cases[7].inst.Orders[i] = ok
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := SolverV1(context.Background(), tc.inst, tc.target, nil); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestGetSolverAndDispatcher(t *testing.T) {
	for _, v := range []string{"", "v1"} {
		solve, err := GetSolver(v)
		if err != nil {
			t.Fatalf("GetSolver(%q): %v", v, err)
		}

		inst := pb.Instance{Candidates: 2, Orders: []pb.Order{
			{First: 0, Second: 1, Price: 0.75, Quantity: 1},
			{First: 1, Second: 0, Price: 0.75, Quantity: 1},
		}}
		var picked []uint32
		got, err := solve(context.Background(), inst, 0.5, &picked)
		if err != nil || !got || len(picked) != 2 {
			t.Errorf("GetSolver(%q): got (%v, %v, %v), want (true, nil, [0 1])", v, got, err, picked)
		}

		if _, err := solve(context.Background(), inst); err == nil {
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

	inst := pb.Instance{Candidates: 9, Orders: []pb.Order{{First: 0, Second: 1, Price: 0.5, Quantity: 1}}}
	if _, err := SolverV1(ctx, inst, 0.1, nil); err != context.Canceled {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
