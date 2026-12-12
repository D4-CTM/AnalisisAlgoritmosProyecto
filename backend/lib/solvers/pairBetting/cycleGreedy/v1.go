// Package cyclegreedy is a heuristic for the pair betting auctioneer problem: it looks for cycles of 2 and 3 bets
// ("a before b", "b before a" and "a before b", "b before c", "c before a"), which no finishing order can make all
// win, and accepts the most profitable ones that share no order until their profit reaches the target.
package cyclegreedy

import (
	pb "backend/lib/structures/pairBets"
	"context"
	"fmt"
	"slices"
)

// Slack for float rounding when profit is compared with the target.
const EPSILON = 1e-9

// A cycle of bets: the indices of its orders and the profit it guarantees on its own.
type cycle struct {
	orders []uint32
	profit float64
}

// Returns the risk-free profit of accepting only the orders in `orders`, a cycle of bets: the revenue minus the
// worst payout. In the worst case every bet wins but one, the one with the smallest quantity.
func cycleProfit(inst pb.Instance, orders []uint32) float64 {
	var revenue, payout float64
	smallest := inst.Orders[orders[0]].Quantity
	for _, i := range orders {
		o := inst.Orders[i]
		revenue += o.Price * float64(o.Quantity)
		payout += float64(o.Quantity)
		smallest = min(smallest, o.Quantity)
	}

	return revenue - (payout - float64(smallest))
}

// Reports whether accepting disjoint cycles of 2 and 3 bets from `inst.Orders` guarantees a profit of at least
// `target`. Cycles are taken greedily, most profitable first, skipping any that reuses an order. Disjoint cycles
// are safe to add up: the worst payout of their union is at most the sum of their worst payouts.
//
// It's a heuristic: false means no such cycles were found, not that no profitable subset exists.
//
// When the answer is true and `out` is non-nil, `*out` gets the indices of the accepted orders, ascending.
// Fails if `inst` is invalid, `target` is not positive, or with ctx.Err() once `ctx` is done.
func SolverV1(ctx context.Context, inst pb.Instance, target float64, out *[]uint32) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if err := inst.Validate(); err != nil {
		return false, err
	}

	if !(target > 0) {
		return false, fmt.Errorf("Invalid target profit %v. Expected: a positive number", target)
	}

	orders := inst.Orders
	m := uint32(len(orders))
	var cycles []cycle

	for i := range m {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		for j := i + 1; j < m; j++ {
			if orders[i].First == orders[j].Second && orders[i].Second == orders[j].First {
				cycles = append(cycles, cycle{orders: []uint32{i, j}})
			}
		}

		// i: a before b, j: b before c, k: c before a. Keeping i the smallest finds each cycle once.
		for j := i + 1; j < m; j++ {
			if orders[j].First != orders[i].Second {
				continue
			}
			for k := i + 1; k < m; k++ {
				if k != j && orders[k].First == orders[j].Second && orders[k].Second == orders[i].First {
					cycles = append(cycles, cycle{orders: []uint32{i, j, k}})
				}
			}
		}
	}

	for i := range cycles {
		cycles[i].profit = cycleProfit(inst, cycles[i].orders)
	}
	cycles = slices.DeleteFunc(cycles, func(c cycle) bool { return c.profit <= 0 })

	slices.SortStableFunc(cycles, func(a, b cycle) int {
		if a.profit > b.profit {
			return -1
		}
		if a.profit < b.profit {
			return 1
		}
		return 0
	})

	used := make([]bool, m)
	var total float64
	var picked []uint32

	for _, c := range cycles {
		if slices.ContainsFunc(c.orders, func(i uint32) bool { return used[i] }) {
			continue
		}

		for _, i := range c.orders {
			used[i] = true
		}
		total += c.profit
		picked = append(picked, c.orders...)

		if total >= target-EPSILON {
			if out != nil {
				slices.Sort(picked)
				*out = picked
			}
			return true, nil
		}
	}

	return false, nil
}
