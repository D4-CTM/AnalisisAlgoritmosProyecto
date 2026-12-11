package clique

import (
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Registers the Clique flags on fs. The returned Benchmark holds their values once fs is parsed.
func New(fs *flag.FlagSet) *Benchmark {
	b := &Benchmark{
		VertMin: 12, VertMax: 24,
		DensMin: 0.2, DensMax: 0.7,
		K:       5,
		Solvers: []string{"bk", "bk2", "coreSwap"},
		Timeout: time.Minute,
	}

	fs.Func("vert-range", "vertices per graph as min-max or [min-max], at least 3 (default 12-24)", func(s string) error {
		lo, hi, err := parseRange(s, func(v string) (uint32, error) {
			n, err := strconv.ParseUint(v, 10, 32)
			return uint32(n), err
		})
		if err != nil {
			return err
		}
		if lo < 3 {
			return fmt.Errorf("clique benchmark requires at least 3 vertices")
		}

		b.VertMin, b.VertMax = lo, hi
		return nil
	})

	fs.Func("density", "edge density as min-max within (0, 1] (default 0.2-0.7)", func(s string) error {
		lo, hi, err := parseRange(s, func(v string) (float64, error) { return strconv.ParseFloat(v, 64) })
		if err != nil {
			return err
		}
		if lo <= 0 || hi > 1 {
			return fmt.Errorf("the density must be within (0, 1]")
		}

		b.DensMin, b.DensMax = lo, hi
		return nil
	})

	fs.Func("k", "target clique size, at least 1 (default 5)", func(s string) error {
		n, err := strconv.ParseUint(s, 10, 32)
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("k must be at least 1")
		}
		b.K = uint32(n)
		return nil
	})

	fs.Func("solvers", "comma separated solvers: bk, bk2, coreSwap, coreSwapDebug (default bk,bk2,coreSwap)", func(s string) error {
		names := strings.Split(s, ",")
		for _, name := range names {
			if _, ok := solverTable[name]; !ok {
				return fmt.Errorf("unknown solver %q. Expected: bk, bk2, coreSwap or coreSwapDebug", name)
			}
		}

		b.Solvers = slices.Compact(names)
		return nil
	})

	fs.DurationVar(&b.Timeout, "timeout-on", b.Timeout, "per solver run limit, e.g. 30s or 2m. 0 disables it")
	fs.Uint64Var(&b.Seed, "seed", 0, "seeds the generated dataset, so the same seed and flags give the same graphs. 0 is unseeded")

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
