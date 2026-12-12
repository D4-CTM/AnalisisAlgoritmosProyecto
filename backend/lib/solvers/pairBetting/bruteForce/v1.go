// Package bruteforce solves the pair betting auctioneer problem by exhaustive search: every one of the n!
// finishing orders is tried to find each outcome's winning orders, then every subset of orders is tried.
package bruteforce

import (
	pb "backend/lib/structures/pairBets"
	"context"
	"fmt"
	"math/bits"
)

// Most candidates accepted: n! permutations are enumerated, so anything larger never finishes.
const MAX_CANDIDATES = 20

// Most orders accepted: a subset of orders is a uint64 bitmask and 2^MAX_ORDERS must fit in it.
const MAX_ORDERS = 63

// Slack for float rounding when profit is compared with the target.
const EPSILON = 1e-9

// Enumeration state shared by every permutation.
type permSolver struct {
	ordersOf [][]uint32          // ordersOf[c]: orders "c before j", by index
	second   []uint32            // second[o]: the candidate order `o` needs to finish after
	outcomes map[uint64]struct{} // distinct sets of winning orders, one bitmask per outcome
	verts    uint32
	ctx      context.Context
	steps    uint32 // `permute` calls so far; ctx is checked every 2^16 of them
}

// Reports whether the auctioneer can accept a subset of `inst.Orders`, each one whole (indivisible), so that the
// revenue minus the payout is at least `target` for every finishing order of the candidates.
//
// It first enumerates the n! permutations to collect the distinct sets of winning orders, then tries the 2^m
// subsets of orders against each of them.
//
// When the answer is true and `out` is non-nil, `*out` gets the indices of the accepted orders, ascending.
// Fails if `inst` is invalid, has more than MAX_CANDIDATES candidates or MAX_ORDERS orders, `target` is not
// positive, or with ctx.Err() once `ctx` is done.
//
// Function created by claude
func SolverV1(ctx context.Context, inst pb.Instance, target float64, out *[]uint32) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if err := inst.Validate(); err != nil {
		return false, err
	}

	if inst.Candidates > MAX_CANDIDATES {
		return false, fmt.Errorf("Too many candidates: %d. Expected: at most %d", inst.Candidates, MAX_CANDIDATES)
	}

	m := uint32(len(inst.Orders))
	if m > MAX_ORDERS {
		return false, fmt.Errorf("Too many orders: %d. Expected: at most %d", m, MAX_ORDERS)
	}

	if !(target > 0) {
		return false, fmt.Errorf("Invalid target profit %v. Expected: a positive number", target)
	}

	s := permSolver{
		ordersOf: make([][]uint32, inst.Candidates),
		second:   make([]uint32, m),
		outcomes: make(map[uint64]struct{}),
		verts:    inst.Candidates,
		ctx:      ctx,
	}
	for i, o := range inst.Orders {
		s.ordersOf[o.First] = append(s.ordersOf[o.First], uint32(i))
		s.second[i] = o.Second
	}

	if err := s.permute(0, 0, 0); err != nil {
		return false, err
	}

	revenue := make([]float64, m)
	payout := make([]float64, m)
	for i, o := range inst.Orders {
		revenue[i] = o.Price * float64(o.Quantity)
		payout[i] = float64(o.Quantity)
	}

	var steps uint32 // subsets tried so far; ctx is checked every 2^16 of them
	for sub := uint64(1); sub < uint64(1)<<m; sub++ {
		steps++
		if steps&0xFFFF == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}

		budget := maskSum(revenue, sub) - target + EPSILON
		if budget < 0 {
			continue
		}

		safe := true
		for wins := range s.outcomes {
			if maskSum(payout, sub&wins) > budget {
				safe = false
				break
			}
		}

		if safe {
			if out != nil {
				*out = maskIndices(sub)
			}
			return true, nil
		}
	}

	return false, nil
}

// Places one more candidate after the `count` already in `used`, in every possible way. `wins` holds the orders
// already decided as won: placing `c` wins every "c before j" whose `j` is not placed yet. A full permutation
// records its `wins` in `outcomes`.
func (s *permSolver) permute(used uint32, count uint32, wins uint64) error {
	s.steps++
	if s.steps&0xFFFF == 0 {
		if err := s.ctx.Err(); err != nil {
			return err
		}
	}

	if count == s.verts {
		s.outcomes[wins] = struct{}{}
		return nil
	}

	for c := range s.verts {
		if used>>c&1 == 1 {
			continue
		}

		next := wins
		for _, o := range s.ordersOf[c] {
			if used>>s.second[o]&1 == 0 {
				next |= uint64(1) << o
			}
		}

		if err := s.permute(used|1<<c, count+1, next); err != nil {
			return err
		}
	}

	return nil
}

// Returns the sum of `values[i]` over the bits `i` set in `mask`.
func maskSum(values []float64, mask uint64) float64 {
	var sum float64
	for mask != 0 {
		sum += values[bits.TrailingZeros64(mask)]
		mask &= mask - 1
	}
	return sum
}

// Returns the indices of the bits set in `mask`, ascending.
func maskIndices(mask uint64) []uint32 {
	res := make([]uint32, 0, bits.OnesCount64(mask))
	for mask != 0 {
		res = append(res, uint32(bits.TrailingZeros64(mask)))
		mask &= mask - 1
	}
	return res
}
