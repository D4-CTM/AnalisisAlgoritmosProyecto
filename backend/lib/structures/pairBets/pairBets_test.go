package pairbets_test

import (
	bf "backend/lib/solvers/pairBetting/bruteForce"
	pb "backend/lib/structures/pairBets"
	"context"
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
)

// Checks what every generated instance must hold: the requested sizes, Validate passes, and prices sit on the
// PRICE_TICKS grid with quantities in [1, MAX_QUANTITY].
func checkInstance(t *testing.T, inst pb.Instance, candidates, orders uint32) {
	t.Helper()
	if inst.Candidates != candidates || uint32(len(inst.Orders)) != orders {
		t.Fatalf("got (%d, %d), want (%d, %d)", inst.Candidates, len(inst.Orders), candidates, orders)
	}
	if err := inst.Validate(); err != nil {
		t.Fatal(err)
	}
	for i, o := range inst.Orders {
		if ticks := o.Price * pb.PRICE_TICKS; math.Abs(ticks-math.Round(ticks)) > 1e-6 {
			t.Fatalf("order #%d: price %v is not a multiple of 1/%d", i, o.Price, pb.PRICE_TICKS)
		}
		if o.Quantity > pb.MAX_QUANTITY {
			t.Fatalf("order #%d: quantity %d above %d", i, o.Quantity, pb.MAX_QUANTITY)
		}
	}
}

func TestRandom(t *testing.T) {
	sizes := []struct{ candidates, orders uint32 }{{2, 0}, {2, 1}, {3, 10}, {8, 40}}
	for _, s := range sizes {
		inst, err := pb.Random(s.candidates, s.orders)
		if err != nil {
			t.Fatalf("%+v: %v", s, err)
		}
		checkInstance(t, inst, s.candidates, s.orders)
	}
}

func TestProfitablePlantsASolution(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 3))
	for trial := range 100 {
		candidates := 2 + r.Uint32N(5)
		orders := 2 + r.Uint32N(10)
		target := float64(1+r.IntN(4*pb.MAX_QUANTITY)) / 4

		inst, err := pb.ProfitableWith(r, candidates, orders, target)
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		checkInstance(t, inst, candidates, orders)

		ok, err := bf.SolverV1(context.Background(), inst, target, nil)
		if err != nil || !ok {
			t.Fatalf("trial %d: expected a planted solution for target %v, got (%v, %v) on %+v", trial, target, ok, err, inst)
		}
	}
}

func TestSeededCreatorsDeterministic(t *testing.T) {
	r1, err := pb.RandomWith(rand.New(rand.NewPCG(7, 7)), 6, 20)
	if err != nil {
		t.Fatal(err)
	}
	r2, _ := pb.RandomWith(rand.New(rand.NewPCG(7, 7)), 6, 20)
	if !reflect.DeepEqual(r1, r2) {
		t.Error("RandomWith: same seed produced different instances")
	}

	p1, err := pb.ProfitableWith(rand.New(rand.NewPCG(7, 7)), 6, 20, 1.5)
	if err != nil {
		t.Fatal(err)
	}
	p2, _ := pb.ProfitableWith(rand.New(rand.NewPCG(7, 7)), 6, 20, 1.5)
	if !reflect.DeepEqual(p1, p2) {
		t.Error("ProfitableWith: same seed produced different instances")
	}
}

func TestCreatorErrors(t *testing.T) {
	if _, err := pb.Random(1, 5); err == nil {
		t.Error("Random with 1 candidate: expected an error")
	}

	cases := []struct {
		name               string
		candidates, orders uint32
		target             float64
	}{
		{"one candidate", 1, 5, 1},
		{"one order", 3, 1, 1},
		{"zero target", 3, 5, 0},
		{"negative target", 3, 5, -1},
		{"target above MAX_QUANTITY", 3, 5, pb.MAX_QUANTITY + 0.5},
	}
	for _, tc := range cases {
		if _, err := pb.Profitable(tc.candidates, tc.orders, tc.target); err == nil {
			t.Errorf("Profitable %s: expected an error", tc.name)
		}
	}
}

func TestGetCreator(t *testing.T) {
	create, err := pb.GetCreator("random")
	if err != nil {
		t.Fatal(err)
	}
	inst, err := create(4, 12)
	if err != nil {
		t.Fatal(err)
	}
	checkInstance(t, inst, 4, 12)

	seeded, err := pb.GetSeededCreator("random")
	if err != nil {
		t.Fatal(err)
	}
	a, _ := seeded(rand.New(rand.NewPCG(1, 1)), 4, 12)
	b, _ := seeded(rand.New(rand.NewPCG(1, 1)), 4, 12)
	if !reflect.DeepEqual(a, b) {
		t.Error("GetSeededCreator: same seed produced different instances")
	}

	if _, err := pb.GetCreator("nope"); err == nil {
		t.Error("GetCreator(\"nope\"): expected an error")
	}
	if _, err := pb.GetSeededCreator("nope"); err == nil {
		t.Error("GetSeededCreator(\"nope\"): expected an error")
	}
}
