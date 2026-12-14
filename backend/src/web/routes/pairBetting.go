package routes

import (
	"backend/lib/solvers"
	pbbf "backend/lib/solvers/pairBetting/bruteForce"
	cg "backend/lib/solvers/pairBetting/cycleGreedy"
	pb "backend/lib/structures/pairBets"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Most orders a generated instance may ask for, so a request can't make the server allocate without bound.
const MAX_BET_ORDERS uint32 = 1 << 16

// Target profit used when `?target=` is missing, the same as the CLI's `-target` default.
const DEFAULT_BET_TARGET float64 = 1

// The pair betting solvers served over HTTP, by `:solver` name (the CSV's solver_type).
var pairBettingSolvers = map[string]struct {
	get     func(version string) (solvers.SolverFunc, error)
	version string // used when `:version` is missing
}{
	"bruteForce":  {pbbf.GetSolver, pbbf.DEFAULT_VERSION},
	"cycleGreedy": {cg.GetSolver, cg.DEFAULT_VERSION},
}

type createBetsRequest struct {
	Candidates uint32  `json:"candidates" binding:"required"`
	Orders     uint32  `json:"orders" binding:"required"`
	Target     float64 `json:"target"`
}

// Binds the body of a creation request and checks the order count against MAX_BET_ORDERS.
//
// Function created by claude
func bindCreateBets(c *gin.Context) (createBetsRequest, error) {
	var req createBetsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return req, err
	}

	if req.Orders > MAX_BET_ORDERS {
		return req, fmt.Errorf("Too many orders: %d. Expected: at most %d", req.Orders, MAX_BET_ORDERS)
	}

	return req, nil
}

// Generates a pair betting instance with `:creationStrategy` ("random") from `{candidates, orders}`.
// Answers the instance itself: `{candidates, orders: [{first, second, price, quantity}]}`.
//
// Function created by claude
func CreatePairBets(c *gin.Context) {
	req, err := bindCreateBets(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	create, err := pb.GetCreator(c.Param("creationStrategy"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	inst, err := create(req.Candidates, req.Orders)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, inst)
}

// Generates a pair betting instance guaranteed to hold a subset of orders with a risk-free profit of at least
// `target`, from `{candidates, orders, target}`. Answers the instance, like CreatePairBets.
//
// Function created by claude
func CreateProfitableBets(c *gin.Context) {
	req, err := bindCreateBets(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	inst, err := pb.Profitable(req.Candidates, req.Orders, req.Target)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, inst)
}

// Checks whether the auctioneer can accept a subset of the body's orders with a risk-free profit of at least
// `?target=` (DEFAULT_BET_TARGET when missing), using `:solver` ("bruteForce" or "cycleGreedy") at `:version`.
// The body is an instance as returned by the creation routes. Answers the indices of the accepted orders.
//
// Function created by claude
func PairBettingSolver(c *gin.Context) {
	name := c.Param("solver")
	entry, ok := pairBettingSolvers[name]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid pair betting solver %q. Expected: bruteForce or cycleGreedy", name)})
		return
	}

	version := c.Param("version")
	if version == "" {
		version = entry.version
	}

	solve, err := entry.get(version)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target := DEFAULT_BET_TARGET
	if t := c.Query("target"); t != "" {
		target, err = strconv.ParseFloat(t, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid target query parameter %q. Expected: a positive number", t)})
			return
		}
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MAX_GRAPH_BODY_BYTES)
	var inst pb.Instance
	if err := c.ShouldBindJSON(&inst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	accepted := []uint32{}
	profitable, dur, err := solvers.ExecuteSolver(c.Request.Context(), solve, inst, target, &accepted)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"profitable": profitable,
		"target":     target,
		"accepted":   accepted,
		"solver":     name,
		"version":    version,
		"duration": gin.H{
			"nanoseconds":  dur.Nanoseconds(),
			"microseconds": dur.Microseconds(),
			"milliseconds": dur.Milliseconds(),
		},
	})
}
