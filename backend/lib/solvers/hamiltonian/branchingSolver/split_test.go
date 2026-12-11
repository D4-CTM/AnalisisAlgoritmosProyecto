package branchingsolver

import (
	bruteforce "backend/lib/solvers/hamiltonian/bruteForce"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/pathCover/core/testgraphs"
	reductions "backend/lib/solvers/hamiltonian/reductions/core"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestSplitStitchesCycle(t *testing.T) {
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 10, testgraphs.TwoK4s)
	s := testgraphs.FreshState(t, 10, testgraphs.TwoK4s)
	cfg := DefaultConfig()
	cfg.Reduce, cfg.Build = testgraphs.Checked(t, cfg.Reduce), testgraphs.Checked(t, cfg.Build)

	solveSide := func(ctx context.Context, c *pathcover.State) error { return solve(ctx, c, cfg) }
	reduceSide := func(ctx context.Context, c *pathcover.State) error { return pathcover.Repeat(ctx, c, cfg.Reduce) }
	didSplit, err := reductions.Split(context.Background(), s, cfg.Seed, solveSide, reduceSide)
	if err != nil || !didSplit {
		t.Fatalf("split %v, err %v", didSplit, err)
	}
	if s.Status != pathcover.Found {
		t.Fatalf("status %v, want found", s.Status)
	}
	if err := testgraphs.ValidCycle(g, s.Cycle); err != nil {
		t.Error(err)
	}
}

func TestSplitProvesNone(t *testing.T) {
	// The side {2, 3, 4, 5} is a star from 2: no path from 0 to 1 goes through all of it, though no reduction on the
	// whole graph sees that.
	edges := [][2]uint32{{0, 2}, {2, 3}, {2, 4}, {2, 5}, {3, 1}, {4, 1}, {5, 0}, {3, 0}, {4, 0}}
	edges = append(append(edges, testgraphs.Shift(testgraphs.Complete(4), 6)...), [2]uint32{0, 6}, [2]uint32{0, 7}, [2]uint32{1, 8}, [2]uint32{1, 9})
	g := testgraphs.FromEdges(t, graph.BIT_MAP, 10, edges)
	if want, err := bruteforce.SolverV2(context.Background(), g); err != nil || want {
		t.Fatalf("brute force says %v (err %v); the test needs a graph with no cycle", want, err)
	}

	cfg := DefaultConfig()
	cfg.Reduce, cfg.Build = testgraphs.Checked(t, cfg.Reduce), testgraphs.Checked(t, cfg.Build)
	out, err := Solve(context.Background(), g, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != pathcover.ProvenNone {
		t.Errorf("status %v, want provenNone", out.Status)
	}
}

// Graphs built around a cut {0, 1} with two random sides, checked against brute force; the split runs on every one
// the reductions leave open.
func TestSplitAgainstBruteForce(t *testing.T) {
	perCase := 40
	if testing.Short() {
		perCase = 4
	}

	r := rand.New(rand.NewPCG(13, 0))
	for sideA := uint32(2); sideA <= 5; sideA++ {
		for sideB := sideA; sideA+sideB+2 <= 12; sideB++ {
			for _, density := range []float64{0.4, 0.7} {
				for i := range perCase {
					n := sideA + sideB + 2
					edges := cutGraph(r, sideA, sideB, density)
					g := testgraphs.FromEdges(t, graph.BIT_MAP, n, edges)
					want, err := bruteforce.SolverV2(context.Background(), g)
					if err != nil {
						continue
					}

					what := fmt.Sprintf("sides %d+%d d=%.1f #%d", sideA, sideB, density, i)
					cfg := DefaultConfig()
					cfg.Reduce, cfg.Build = testgraphs.Checked(t, cfg.Reduce), testgraphs.Checked(t, cfg.Build)
					out, err := Solve(context.Background(), testgraphs.Shuffled(t, g, r), cfg)
					if err != nil {
						t.Fatalf("%s: %v", what, err)
					}
					if out.Status == pathcover.ProvenNone && want {
						t.Errorf("%s: proved no cycle in a Hamiltonian graph", what)
					}
					if out.Status == pathcover.Found && !want {
						t.Errorf("%s: found a cycle brute force says isn't there", what)
					}
				}
			}
		}
	}
}

// cutGraph returns the edges of a graph whose vertices 2.. are split into a side of sideA and one of sideB, with edges
// inside each side and to 0 and 1 at random but none across.
func cutGraph(r *rand.Rand, sideA, sideB uint32, density float64) [][2]uint32 {
	var edges [][2]uint32
	for _, side := range [][2]uint32{{2, 2 + sideA}, {2 + sideA, 2 + sideA + sideB}} {
		members := []uint32{0, 1}
		for v := side[0]; v < side[1]; v++ {
			members = append(members, v)
		}
		for i, u := range members {
			for _, v := range members[i+1:] {
				if v > 1 && r.Float64() < density {
					edges = append(edges, [2]uint32{u, v})
				}
			}
		}
	}

	return edges
}
