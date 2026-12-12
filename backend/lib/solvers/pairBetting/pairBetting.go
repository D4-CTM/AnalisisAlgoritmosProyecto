// Package pairbetting groups the solvers for the pair betting auctioneer (matching) problem: accept a subset of
// orders whose revenue covers the payout in every outcome and leaves a profit of at least `target`.
package pairbetting

import (
	"backend/lib/solvers"
	pb "backend/lib/structures/pairBets"
	"context"
)

// Wraps a pair betting solver into a solvers.SolverFunc taking:
//   - args[0]: `inst` (pairbets.Instance) — the candidates and the orders placed on them.
//   - args[1]: `target` (float64) — minimum risk-free profit the accepted orders must guarantee (must be > 0).
//   - args[2]: `out` (*[]uint32, optional) — filled with the indices of the accepted orders when the answer is true.
func InstanceAndTarget(solve func(context.Context, pb.Instance, float64, *[]uint32) (bool, error)) solvers.SolverFunc {
	return func(ctx context.Context, args ...any) (bool, error) {
		inst, err := solvers.Arg[pb.Instance](args, 0)
		if err != nil {
			return false, err
		}

		target, err := solvers.Arg[float64](args, 1)
		if err != nil {
			return false, err
		}

		out, err := solvers.OptArg[*[]uint32](args, 2)
		if err != nil {
			return false, err
		}

		return solve(ctx, inst, target, out)
	}
}
