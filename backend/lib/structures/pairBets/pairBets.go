// Package pairbets holds the pair betting instance (Chen, Fortnow, Nikolova and Pennock, "Betting on Permutations",
// EC 2007): `n` candidates finish in some order, and every order bets that one candidate finishes before another.
package pairbets

import (
	"fmt"
	"math"
)

// A bet "`First` finishes before `Second`". It pays 1 per unit when it wins and 0 otherwise.
// The bettor pays up to `Price` (in [0, 1]) per unit for `Quantity` units.
type Order struct {
	First    uint32  `json:"first"`
	Second   uint32  `json:"second"`
	Price    float64 `json:"price"`
	Quantity uint32  `json:"quantity"`
}

// A pair betting market: `Candidates` racers, labeled 0..Candidates-1, and the orders placed on them.
type Instance struct {
	Candidates uint32  `json:"candidates"`
	Orders     []Order `json:"orders"`
}

// Fails when there are fewer than 2 candidates, or an order names an unknown or repeated candidate, has a price
// outside [0, 1] or a quantity of 0.
func (inst Instance) Validate() error {
	if inst.Candidates < 2 {
		return fmt.Errorf("Pair betting requires at least 2 candidates. Received %d", inst.Candidates)
	}

	for i, o := range inst.Orders {
		if o.First >= inst.Candidates || o.Second >= inst.Candidates {
			return fmt.Errorf("Order #%d names candidate %d or %d. Expected: candidates below %d", i, o.First, o.Second, inst.Candidates)
		}

		if o.First == o.Second {
			return fmt.Errorf("Order #%d bets candidate %d against itself. Expected: two different candidates", i, o.First)
		}

		if math.IsNaN(o.Price) || o.Price < 0 || o.Price > 1 {
			return fmt.Errorf("Order #%d has price %v. Expected: a price in [0, 1]", i, o.Price)
		}

		if o.Quantity == 0 {
			return fmt.Errorf("Order #%d has quantity 0. Expected: at least 1 unit", i)
		}
	}

	return nil
}
