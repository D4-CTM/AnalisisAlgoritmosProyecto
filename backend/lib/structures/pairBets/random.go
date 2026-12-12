package pairbets

import (
	"fmt"
	"math/rand/v2"
)

// Largest quantity a generated order asks for.
const MAX_QUANTITY = 10

// Generated prices are multiples of 1/PRICE_TICKS (cents).
const PRICE_TICKS = 100

// Creates `orders` orders on `candidates` candidates, each between two distinct random candidates, with a random
// price in [0, 1] (in cents) and a random quantity in [1, MAX_QUANTITY].
// There is no guarantee a profitable subset exists (nor that it doesn't).
//
// candidates: at least 2.
//
// Function created by claude
func Random(candidates, orders uint32) (Instance, error) {
	return RandomWith(global, candidates, orders)
}

// Random, drawing every choice from `r`: the same seed gives the same instance.
//
// Function created by claude
func RandomWith(r *rand.Rand, candidates, orders uint32) (Instance, error) {
	if candidates < 2 {
		return Instance{}, fmt.Errorf("Pair betting requires at least 2 candidates. Received %d", candidates)
	}

	inst := Instance{Candidates: candidates, Orders: make([]Order, orders)}
	for i := range inst.Orders {
		first := r.Uint32N(candidates)
		second := r.Uint32N(candidates - 1)
		if second >= first {
			second++
		}

		inst.Orders[i] = Order{
			First:    first,
			Second:   second,
			Price:    float64(r.IntN(PRICE_TICKS+1)) / PRICE_TICKS,
			Quantity: 1 + r.Uint32N(MAX_QUANTITY),
		}
	}

	return inst, nil
}
