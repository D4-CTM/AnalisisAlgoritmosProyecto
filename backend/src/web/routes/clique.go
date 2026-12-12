package routes

import (
	"backend/lib/solvers"
	"backend/lib/solvers/clique"
	bk "backend/lib/solvers/clique/bronKerbosch"
	cs "backend/lib/solvers/clique/coreSwap"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type createCliqueRequest struct {
	Verts uint32  `json:"verts" binding:"required"`
	Edges uint32  `json:"edges" binding:"required"`
	K     uint32  `json:"k" binding:"required"`
	Dfm   float32 `json:"dfm"`
}

// Generates an undirected graph guaranteed to contain a k-clique.
func CreateCliqueGraph(c *gin.Context) {
	var req createCliqueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var kind graph.GraphType
	var err error
	if t := c.Query("type"); t != "" {
		kind, err = graph.ParseGraphType(t)
	} else {
		kind, err = creator.KindByDensity(req.Verts, req.Edges, req.Dfm)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	g, err := creator.Clique(req.Verts, req.Edges, req.K, kind)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"kind": g.Kind(),
		"data": g.Data(),
	})
}

func resolveCliqueSolver(name string) (string, solvers.SolverFunc, error) {
	if name == "" {
		name = "coreSwap"
	}

	switch name {
	case "bk":
		fn, err := bk.GetSolver("v1")
		return name, fn, err
	case "bk2":
		fn, err := bk.GetSolver("v2")
		return name, fn, err
	case "coreSwap":
		fn, err := cs.GetSolver("v1")
		return name, fn, err
	default:
		return "", nil, fmt.Errorf("Invalid clique solver %q. Expected: bk, bk2 or coreSwap", name)
	}
}

// Checks whether the graph has a k-clique (`?k=5` by default) using `:solver` ("bk", "bk2" or "coreSwap").
func CliqueSolver(c *gin.Context) {
	solverName, solve, err := resolveCliqueSolver(c.Param("solver"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	k := uint32(5)
	if kParam := c.Query("k"); kParam != "" {
		parsed, err := strconv.ParseUint(kParam, 10, 32)
		if err != nil || parsed == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid k query parameter. Expected an integer >= 1"})
			return
		}
		k = uint32(parsed)
	}

	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var picked []uint32
	hasClique, dur, err := solvers.ExecuteSolver(c.Request.Context(), solve, g, k, &picked)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"hasClique": hasClique,
		"k":         k,
		"clique":    picked,
		"solver":    solverName,
		"duration": gin.H{
			"nanoseconds":  dur.Nanoseconds(),
			"microseconds": dur.Microseconds(),
			"milliseconds": dur.Milliseconds(),
		},
	})
}

// Runs the selected k-clique solver (`?solver=coreSwap|bk|bk2`, default `coreSwap`) on the
// Casino VIP Collusion Detector scenario (18 players, target syndicate size k=5).
func CasinoDemo(c *gin.Context) {
	solverName, solve, err := resolveCliqueSolver(c.Query("solver"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	g, players, edges := clique.CasinoScenario()
	const k uint32 = 5

	var picked []uint32
	hasClique, dur, err := solvers.ExecuteSolver(c.Request.Context(), solve, g, k, &picked)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	suspects := make([]clique.CasinoPlayer, 0, len(picked))
	for _, id := range picked {
		if int(id) < len(players) {
			suspects = append(suspects, players[id])
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"scenario":  "Casino VIP Collusion Detector",
		"k":         k,
		"players":   players,
		"edges":     edges,
		"hasClique": hasClique,
		"suspects":  suspects,
		"clique":    picked,
		"solver":    solverName,
		"duration": gin.H{
			"nanoseconds":  dur.Nanoseconds(),
			"microseconds": dur.Microseconds(),
			"milliseconds": dur.Milliseconds(),
		},
	})
}
