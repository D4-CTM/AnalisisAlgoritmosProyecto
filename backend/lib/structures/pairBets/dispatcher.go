package pairbets

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
)

// Builds an instance with `candidates` candidates and exactly `orders` orders.
type CreatorFunc func(candidates, orders uint32) (Instance, error)

// A CreatorFunc that draws every random choice from `r`: the same seed builds the same instance.
type SeededCreatorFunc func(r *rand.Rand, candidates, orders uint32) (Instance, error)

var creators = map[string]SeededCreatorFunc{
	"random": RandomWith,
}

// Returns the seeded creator registered as `strategy` ("random").
func GetSeededCreator(strategy string) (SeededCreatorFunc, error) {
	create, ok := creators[strategy]
	if !ok {
		names := slices.Sorted(maps.Keys(creators))
		return nil, fmt.Errorf("Invalid creation strategy %q. Expected: %s", strategy, strings.Join(names, ", "))
	}

	return create, nil
}

// Returns the creator registered as `strategy` ("random"), unseeded.
func GetCreator(strategy string) (CreatorFunc, error) {
	create, err := GetSeededCreator(strategy)
	if err != nil {
		return nil, err
	}

	return func(candidates, orders uint32) (Instance, error) {
		return create(global, candidates, orders)
	}, nil
}

// Draws from math/rand/v2's top-level functions: unseeded and safe for concurrent use.
type globalSource struct{}

// A random number from math/rand/v2's top-level generator.
// Function created by claude
func (globalSource) Uint64() uint64 {
	return rand.Uint64()
}

// The generator of the unseeded creators (Random, Profitable).
var global = rand.New(globalSource{})
