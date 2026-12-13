package routes

import (
	"backend/lib/solvers"
	"backend/lib/solvers/clique"
	bk "backend/lib/solvers/clique/bronKerbosch"
	cs "backend/lib/solvers/clique/coreSwap"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"fmt"
	"math/bits"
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

type solverRunSummary struct {
	HasClique  bool     `json:"hasClique"`
	Clique     []uint32 `json:"clique"`
	DurationNs int64    `json:"durationNs"`
}

type solverComparison struct {
	CoreSwap solverRunSummary `json:"coreSwap"`
	BK       solverRunSummary `json:"bk"`
	BK2      solverRunSummary `json:"bk2"`
}

type traceResponse struct {
	Scenario    string                `json:"scenario"`
	Title       string                `json:"title"`
	Subtitle    string                `json:"subtitle"`
	Description string                `json:"description"`
	K           uint32                `json:"k"`
	Players     []clique.CasinoPlayer `json:"players"`
	Edges       [][2]uint32           `json:"edges"`
	Trace       cs.TraceResult        `json:"trace"`
	Comparison  solverComparison      `json:"comparison"`
}

type customTraceRequest struct {
	Verts   uint32 `json:"verts" binding:"required"`
	Edges   uint32 `json:"edges"`
	K       uint32 `json:"k" binding:"required"`
	Planted bool   `json:"planted"`
}

var generatedVIPRoles = []string{
	"Poker Pro",
	"High Roller",
	"Blackjack VIP",
	"Roulette VIP",
	"Baccarat VIP",
	"Craps VIP",
	"Sportsbook VIP",
	"Slots VIP",
}

func runSolverSummary(ctx context.Context, solverName string, g graph.Graph, k uint32) (solverRunSummary, error) {
	_, solve, err := resolveCliqueSolver(solverName)
	if err != nil {
		return solverRunSummary{}, err
	}

	var picked []uint32
	hasClique, dur, err := solvers.ExecuteSolver(ctx, solve, g, k, &picked)
	if err != nil {
		return solverRunSummary{}, err
	}
	if picked == nil {
		picked = []uint32{}
	}

	return solverRunSummary{
		HasClique:  hasClique,
		Clique:     picked,
		DurationNs: dur.Nanoseconds(),
	}, nil
}

func buildTracePayload(ctx context.Context, spec clique.CasinoScenarioSpec) (traceResponse, error) {
	trace, err := cs.TraceV1(ctx, spec.Graph, spec.K)
	if err != nil {
		return traceResponse{}, err
	}

	csSummary, err := runSolverSummary(ctx, "coreSwap", spec.Graph, spec.K)
	if err != nil {
		return traceResponse{}, err
	}
	bkSummary, err := runSolverSummary(ctx, "bk", spec.Graph, spec.K)
	if err != nil {
		return traceResponse{}, err
	}
	bk2Summary, err := runSolverSummary(ctx, "bk2", spec.Graph, spec.K)
	if err != nil {
		return traceResponse{}, err
	}

	edges := spec.Edges
	if edges == nil {
		edges = [][2]uint32{}
	}

	return traceResponse{
		Scenario:    spec.Key,
		Title:       spec.Title,
		Subtitle:    spec.Subtitle,
		Description: spec.Description,
		K:           spec.K,
		Players:     spec.Players,
		Edges:       edges,
		Trace:       trace,
		Comparison: solverComparison{
			CoreSwap: csSummary,
			BK:       bkSummary,
			BK2:      bk2Summary,
		},
	}, nil
}

func extractBitMapEdges(bmg *graph.BitMapGraph) [][2]uint32 {
	verts := bmg.Vertices()
	words := (verts + 63) / 64
	edges := make([][2]uint32, 0, bmg.Edges())

	for u := range verts {
		base := uint64(u) * uint64(words)
		for w := range words {
			word := bmg.BitMap[base+uint64(w)]
			for word != 0 {
				b := uint32(bits.TrailingZeros64(word))
				v := w*64 + b
				word &= word - 1
				if u < v {
					edges = append(edges, [2]uint32{u, v})
				}
			}
		}
	}
	return edges
}

func buildGeneratedPlayers(verts uint32) []clique.CasinoPlayer {
	players := make([]clique.CasinoPlayer, verts)
	for i := range verts {
		players[i] = clique.CasinoPlayer{
			ID:   i,
			Name: fmt.Sprintf("Player %02d", i+1),
			Role: generatedVIPRoles[int(i)%len(generatedVIPRoles)],
		}
	}
	return players
}

// Returns the full CoreSwap v1 phase trace and live solver comparison (coreSwap, bk, bk2)
// for a Casino VIP scenario (`?scenario=vip|trap|clean`, default `vip`).
func CasinoTrace(c *gin.Context) {
	spec, err := clique.GetCasinoScenario(c.Query("scenario"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payload, err := buildTracePayload(c.Request.Context(), spec)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, payload)
}

// Generates a live VIP table graph (planted k-clique or random connected graph) and returns
// its full CoreSwap v1 trace and live solver comparison in the same schema as CasinoTrace.
func CustomCliqueTrace(c *gin.Context) {
	var req customTraceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Verts < 6 || req.Verts > 30 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid verts value. Expected an integer in [6, 30]"})
		return
	}
	if req.K < 3 || req.K > 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid k value. Expected an integer in [3, 8]"})
		return
	}
	if req.K > req.Verts {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid k value (%d). Expected k <= verts (%d)", req.K, req.Verts)})
		return
	}

	maxEdges := req.Verts * (req.Verts - 1) / 2
	if req.Edges > maxEdges {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid edges value (%d). Expected <= %d", req.Edges, maxEdges)})
		return
	}

	minEdges := req.Verts
	if req.Planted {
		minEdges = req.K * (req.K - 1) / 2
	}
	edgesCount := req.Edges
	if edgesCount < minEdges {
		edgesCount = minEdges
	}

	var (
		g   graph.Graph
		err error
	)
	if req.Planted {
		g, err = creator.Clique(req.Verts, edgesCount, req.K, graph.BIT_MAP)
	} else {
		g, err = creator.Random(req.Verts, edgesCount, graph.BIT_MAP)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bmg := g.(*graph.BitMapGraph)
	modeLabel := "Random VIP Table"
	modeDesc := fmt.Sprintf("Random connected graph with %d players and %d signaling links tested for a %d-player syndicate.", req.Verts, edgesCount, req.K)
	if req.Planted {
		modeLabel = "Planted Syndicate Table"
		modeDesc = fmt.Sprintf("Live generated VIP table with %d players, %d signaling links, and a planted %d-player syndicate.", req.Verts, edgesCount, req.K)
	}

	spec := clique.CasinoScenarioSpec{
		Key:         "custom",
		Title:       modeLabel,
		Subtitle:    fmt.Sprintf("%d players, %d links, target k = %d", req.Verts, edgesCount, req.K),
		Description: modeDesc,
		K:           req.K,
		Graph:       bmg,
		Players:     buildGeneratedPlayers(req.Verts),
		Edges:       extractBitMapEdges(bmg),
	}

	payload, err := buildTracePayload(c.Request.Context(), spec)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, payload)
}
