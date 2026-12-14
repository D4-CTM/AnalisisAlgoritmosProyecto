package hamiltonian

import (
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Registers the Hamiltonian flags on fs. The returned Benchmark holds their values once fs is parsed.
func New(fs *flag.FlagSet) *Benchmark {
	b := &Benchmark{
		VertMin: 8, VertMax: 14,
		DensMin: 0.1, DensMax: 0.5,
		Solvers:    []string{"held", "brute", "branching"},
		Strategies: DEFAULT_STRATEGIES,
		Timeout:    time.Minute,
		Restarts:   100,
	}

	fs.Func("vert-range", "vertices per graph as min-max or [min-max], at least 3 (default 8-14)", func(s string) error {
		lo, hi, err := parseRange(s, func(v string) (uint32, error) {
			n, err := strconv.ParseUint(v, 10, 32)
			return uint32(n), err
		})
		if err != nil {
			return err
		}
		if lo < 3 {
			return fmt.Errorf("a Hamiltonian cycle needs at least 3 vertices")
		}

		b.VertMin, b.VertMax = lo, hi
		return nil
	})

	fs.Func("density", "edge density as min-max within (0, 1]; graphs never get fewer edges than vertices (default 0.1-0.5)", func(s string) error {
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

	fs.Func("solvers", "comma separated solvers: held, brute, branching, branching-debug, branching-dfs, branching-notree, posa, reductions, pathcover, pathcover-restarts, windows (default held,brute,branching)", func(s string) error {
		names := strings.Split(s, ",")
		for _, name := range names {
			if _, ok := solverTable[name]; !ok {
				return fmt.Errorf("unknown solver %q. Expected: held, brute, branching, branching-debug, branching-dfs, branching-notree, posa, reductions, pathcover, pathcover-restarts or windows", name)
			}
		}

		b.Solvers = slices.Compact(names)
		return nil
	})

	fs.Func("strategies", "comma separated graph generators, one drawn per graph with equal odds: hamiltonian, random, nonHamiltonian (default hamiltonian,random)", func(s string) error {
		names := strings.Split(s, ",")
		for _, name := range names {
			if _, ok := edgeBounds[name]; !ok {
				return fmt.Errorf("unknown strategy %q. Expected: hamiltonian, random or nonHamiltonian", name)
			}
		}

		b.Strategies = slices.Compact(names)
		return nil
	})

	fs.DurationVar(&b.Timeout, "timeout-on", b.Timeout, "per solver run limit, e.g. 30s or 2m. 0 disables it")
	fs.Func("max-vertices", "skip graphs with more vertices than this, e.g. 2000 for the FHCP subset. 0 means no limit (default 0)", func(s string) error {
		n, err := strconv.ParseUint(s, 10, 32)
		if err != nil {
			return err
		}

		b.MaxVertices = uint32(n)
		return nil
	})
	fs.Func("restarts", "how many times branching, its variants and pathcover-restarts may start over from a new root (default 100)", func(s string) error {
		n, err := strconv.ParseUint(s, 10, 31)
		if err != nil {
			return err
		}

		b.Restarts = int(n)
		return nil
	})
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
