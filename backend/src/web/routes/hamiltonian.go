package routes

import (
	"backend/lib/solvers"
	bs "backend/lib/solvers/hamiltonian/branchingSolver"
	bf "backend/lib/solvers/hamiltonian/bruteForce"
	pc "backend/lib/solvers/hamiltonian/pathCover"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	"backend/lib/solvers/hamiltonian/posa"
	"backend/lib/solvers/hamiltonian/reductions"
	"backend/lib/solvers/hamiltonian/windows"
	windowcore "backend/lib/solvers/hamiltonian/windows/core"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// `:version` picks the solver ("v1" or "v2"). Without it, hamiltonian.DEFAULT_VERSION is used.
func BruteForceSolver(c *gin.Context) {
	version := c.Param("version")
	if version == "" {
		version = bf.DEFAULT_VERSION
	}

	solve, err := bf.GetSolver(version)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	isHam, dur, err := solvers.ExecuteSolver(c.Request.Context(), solve, g)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"isHamiltonian": isHam,
		"version":       version,
		"duration": gin.H{
			"nanoseconds":  dur.Nanoseconds(),
			"microseconds": dur.Microseconds(),
			"milliseconds": dur.Milliseconds(),
		},
	})
}

// Solver used by CycleSolver when the request doesn't name one.
const DEFAULT_CYCLE_SOLVER = "branching"

// Hamiltonian solvers that can hand back the cycle they found, each taking the graph and an optional
// *pathcover.Outcome.
var cycleSolvers = map[string]func(string) (solvers.SolverFunc, error){
	"branching":  bs.GetSolver,
	"pathCover":  pc.GetSolver,
	"posa":       posa.GetSolver,
	"windows":    windows.GetSolver,
	"reductions": reductions.GetSolver,
	"exactWindow": func(string) (solvers.SolverFunc, error) {
		return pathcover.WithOutcome(exactWindow), nil
	},
}

// Returns the default version of the cycle solver named `name`. An empty string selects DEFAULT_CYCLE_SOLVER.
func getCycleSolver(name string) (string, solvers.SolverFunc, error) {
	if name == "" {
		name = DEFAULT_CYCLE_SOLVER
	}

	get, ok := cycleSolvers[name]
	if !ok {
		return "", nil, fmt.Errorf("Invalid cycle solver %q. Expected: branching, pathCover, posa, windows, reductions or exactWindow", name)
	}

	solve, err := get("")
	return name, solve, err
}

// Searches the graph for a Hamiltonian cycle with the solver named by `:solver` and returns the cycle it found. Unlike
// BruteForceSolver, the answer is three-valued (found, notFound or provenNone), since these solvers may give up.
//
// Function created by claude
func CycleSolver(c *gin.Context) {
	name, solve, err := getCycleSolver(c.Param("solver"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	var out pathcover.Outcome
	isHam, dur, err := solvers.ExecuteSolver(c.Request.Context(), solve, g, &out)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	cycle := []uint32{}
	if isHam {
		cycle = out.Cycle
	}

	c.JSON(http.StatusOK, gin.H{
		"isHamiltonian": isHam,
		"status":        out.Status.String(),
		"cycle":         cycle,
		"solver":        name,
		"duration": gin.H{
			"nanoseconds":  dur.Nanoseconds(),
			"microseconds": dur.Microseconds(),
			"milliseconds": dur.Milliseconds(),
		},
	})
}

// exactWindow searches g as a single window of the exact window search (backtracking up to windowcore.MaxDfsWindow
// vertices, Held–Karp above): a path through every vertex from 0 that ends next to 0 closes into a Hamiltonian cycle.
// Unlike the window solver, it is exact: it finds the cycle or proves there is none. Fails on graphs with more than
// windowcore.MaxHeldKarpWindow vertices, or with ctx.Err() once `ctx` is done.
//
// Function created by claude
func exactWindow(ctx context.Context, g graph.Graph) (pathcover.Outcome, error) {
	n := g.Vertices()
	if n < 3 || n > windowcore.MaxHeldKarpWindow {
		return pathcover.Outcome{}, fmt.Errorf("Exact window search needs between 3 and %d vertices, got %d", windowcore.MaxHeldKarpWindow, n)
	}

	s, err := pathcover.NewState(g, 0)
	if err != nil {
		return pathcover.Outcome{}, err
	}
	if err := s.CheckDegrees(); err != nil {
		return pathcover.Outcome{}, err
	}
	s.SetContext(ctx)

	vertices := make([]uint32, n)
	var ends uint32
	for v := range n {
		vertices[v] = v
		if s.HasEdge(v, 0) {
			ends |= 1 << v
		}
	}

	cycle, ok := windowcore.WindowPath(s, vertices, ends)
	if err := ctx.Err(); err != nil {
		return pathcover.Outcome{}, err
	}
	if !ok {
		return pathcover.Outcome{Status: pathcover.ProvenNone}, nil
	}

	return pathcover.Outcome{Status: pathcover.Found, Cycle: cycle}, nil
}
