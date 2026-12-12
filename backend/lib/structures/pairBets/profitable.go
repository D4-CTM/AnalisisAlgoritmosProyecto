package pairbets

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// Creates an instance like Random that is guaranteed to hold a subset of orders with a risk-free profit of at
// least `target`.
//
// The planted subset is a cycle of bets "c0 before c1", "c1 before c2", …, "c(k-1) before c0" over `k` random
// candidates (2 <= k <= min(candidates, orders)), all with the same quantity `q`. No finishing order can make
// every bet of a cycle win, so the payout is at most (k-1)*q, and each price is set so the revenue covers that
// plus `target`. The cycle's orders end up at random indices among the random ones.
//
// candidates: at least 2. orders: at least 2. target: in (0, MAX_QUANTITY].
//
// Function created by claude
func Profitable(candidates, orders uint32, target float64) (Instance, error) {
	return ProfitableWith(global, candidates, orders, target)
}

// Profitable, drawing every choice from `r`: the same seed gives the same instance.
//
// Function created by claude
func ProfitableWith(r *rand.Rand, candidates, orders uint32, target float64) (Instance, error) {
	if orders < 2 {
		return Instance{}, fmt.Errorf("A planted profitable subset needs at least 2 orders. Received %d", orders)
	}

	if !(target > 0) || target > MAX_QUANTITY {
		return Instance{}, fmt.Errorf("Invalid target profit %v. Expected: a number in (0, %d]", target, MAX_QUANTITY)
	}

	inst, err := RandomWith(r, candidates, orders)
	if err != nil {
		return Instance{}, err
	}

	k := 2 + r.Uint32N(min(candidates, orders)-1)
	q := uint32(math.Ceil(target))
	q += r.Uint32N(MAX_QUANTITY - q + 1)

	// k*price*q >= (k-1)*q + target. price <= 1 because target <= q.
	price := min(1, math.Ceil((float64(k-1)+target/float64(q))/float64(k)*PRICE_TICKS)/PRICE_TICKS)

	cycle := r.Perm(int(candidates))[:k]
	for i, idx := range r.Perm(int(orders))[:k] {
		inst.Orders[idx] = Order{
			First:    uint32(cycle[i]),
			Second:   uint32(cycle[(i+1)%int(k)]),
			Price:    price,
			Quantity: q,
		}
	}

	return inst, nil
}
