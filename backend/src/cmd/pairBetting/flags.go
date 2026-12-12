package pairbetting

import (
	pb "backend/lib/structures/pairBets"
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Registers the pair betting flags on fs. The returned Benchmark holds their values once fs is parsed.
func New(fs *flag.FlagSet) *Benchmark {
	b := &Benchmark{
		CandMin: 3, CandMax: 6,
		OrderMin: 6, OrderMax: 12,
		Target:  1,
		Solvers: []string{"bf", "greedy"},
		Timeout: time.Minute,
	}

	parseUint := func(v string) (uint32, error) {
		n, err := strconv.ParseUint(v, 10, 32)
		return uint32(n), err
	}

	fs.Func("candidates", "candidates per instance as min-max or [min-max], at least 2 (default 3-6)", func(s string) error {
		lo, hi, err := parseRange(s, parseUint)
		if err != nil {
			return err
		}
		if lo < 2 {
			return fmt.Errorf("pair betting requires at least 2 candidates")
		}

		b.CandMin, b.CandMax = lo, hi
		return nil
	})

	fs.Func("orders", "orders per instance as min-max or [min-max], at least 2 (default 6-12)", func(s string) error {
		lo, hi, err := parseRange(s, parseUint)
		if err != nil {
			return err
		}
		if lo < 2 {
			return fmt.Errorf("pair betting requires at least 2 orders")
		}

		b.OrderMin, b.OrderMax = lo, hi
		return nil
	})

	fs.Func("target", fmt.Sprintf("minimum risk-free profit, within (0, %d] (default 1)", pb.MAX_QUANTITY), func(s string) error {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return err
		}
		if !(v > 0) || v > pb.MAX_QUANTITY {
			return fmt.Errorf("the target must be within (0, %d]", pb.MAX_QUANTITY)
		}

		b.Target = v
		return nil
	})

	fs.Func("solvers", "comma separated solvers: bf, greedy (default bf,greedy)", func(s string) error {
		names := strings.Split(s, ",")
		for _, name := range names {
			if _, ok := solverTable[name]; !ok {
				return fmt.Errorf("unknown solver %q. Expected: bf or greedy", name)
			}
		}

		b.Solvers = slices.Compact(names)
		return nil
	})

	fs.DurationVar(&b.Timeout, "timeout-on", b.Timeout, "per solver run limit, e.g. 30s or 2m. 0 disables it")
	fs.Uint64Var(&b.Seed, "seed", 0, "seeds the generated dataset, so the same seed and flags give the same instances. 0 is unseeded")

	return b
}

// Parses "min-max" or "[min-max]". A single value sets both ends.
func parseRange[T int | uint32 | float64](s string, parse func(string) (T, error)) (T, T, error) {
	s = strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
	loStr, hiStr, found := strings.Cut(s, "-")
	if !found {
		hiStr = loStr
	}

	lo, err := parse(strings.TrimSpace(loStr))
	if err != nil {
		return 0, 0, err
	}

	hi, err := parse(strings.TrimSpace(hiStr))
	if err != nil {
		return 0, 0, err
	}

	if lo > hi {
		return 0, 0, fmt.Errorf("the range's min (%v) is greater than its max (%v)", lo, hi)
	}

	return lo, hi, nil
}
