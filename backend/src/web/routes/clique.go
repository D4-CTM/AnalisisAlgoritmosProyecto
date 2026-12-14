package routes

import (
	"backend/lib/solvers"
	"backend/lib/solvers/clique"
	bk "backend/lib/solvers/clique/bronKerbosch"
	cs "backend/lib/solvers/clique/coreSwap"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"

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
	HasClique  bool               `json:"hasClique"`
	Clique     []uint32           `json:"clique"`
	DurationNs int64              `json:"durationNs"`
	TimedOut   bool               `json:"timedOut,omitempty"`
	Metrics    *bk.InspectMetrics `json:"metrics,omitempty"`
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

const exactSolverWebTimeout = 3 * time.Second

func runExactSolverSummary(ctx context.Context, solverName string, g graph.Graph, k uint32) (solverRunSummary, error) {
	_, solve, err := resolveCliqueSolver(solverName)
	if err != nil {
		return solverRunSummary{}, err
	}

	solveCtx, cancel := context.WithTimeout(ctx, exactSolverWebTimeout)
	defer cancel()

	var picked []uint32
	start := time.Now()
	hasClique, dur, err := solvers.ExecuteSolver(solveCtx, solve, g, k, &picked)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			// Still capture a brief inspection sample so the UI can show the branching blowup.
			inspectCtx, inspectCancel := context.WithTimeout(ctx, 200*time.Millisecond)
			defer inspectCancel()
			var metrics bk.InspectMetrics
			if solverName == "bk" {
				_, _, metrics, _ = bk.InspectV1(inspectCtx, g, k)
			} else {
				_, _, metrics, _ = bk.InspectV2(inspectCtx, g, k)
			}
			elapsed := time.Since(start)
			if dur > elapsed {
				elapsed = dur
			}
			return solverRunSummary{
				HasClique:  false,
				Clique:     []uint32{},
				DurationNs: elapsed.Nanoseconds(),
				TimedOut:   true,
				Metrics:    &metrics,
			}, nil
		}
		return solverRunSummary{}, err
	}
	if picked == nil {
		picked = []uint32{}
	}

	// Collect exact branching metrics separately so the timed solver run stays uninstrumented.
	inspectCtx, inspectCancel := context.WithTimeout(ctx, exactSolverWebTimeout)
	defer inspectCancel()
	var metrics bk.InspectMetrics
	if solverName == "bk" {
		_, _, metrics, _ = bk.InspectV1(inspectCtx, g, k)
	} else {
		_, _, metrics, _ = bk.InspectV2(inspectCtx, g, k)
	}

	return solverRunSummary{
		HasClique:  hasClique,
		Clique:     picked,
		DurationNs: dur.Nanoseconds(),
		Metrics:    &metrics,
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
	bkSummary, err := runExactSolverSummary(ctx, "bk", spec.Graph, spec.K)
	if err != nil {
		return traceResponse{}, err
	}
	bk2Summary, err := runExactSolverSummary(ctx, "bk2", spec.Graph, spec.K)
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

type customGraphPlayerInput struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

type customGraphTraceRequest struct {
	Title   string                   `json:"title"`
	K       uint32                   `json:"k" binding:"required"`
	Players []customGraphPlayerInput `json:"players" binding:"required"`
	Edges   [][2]uint32              `json:"edges"`
}

// CustomGraphCliqueTrace runs CoreSwap (with full trace) and Bron–Kerbosch v1/v2 on an exact
// user-supplied graph of custom people, roles, signaling edges, and target clique size k.
func CustomGraphCliqueTrace(c *gin.Context) {
	var req customGraphTraceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	verts := uint32(len(req.Players))
	if verts < 3 || verts > 160 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid players count. Expected between 3 and 160 players"})
		return
	}
	if req.K < 2 || req.K > verts {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid k value (%d). Expected 2 <= k <= %d", req.K, verts)})
		return
	}

	g, err := graph.NewEmpty(verts, graph.BIT_MAP)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for _, e := range req.Edges {
		u, v := e[0], e[1]
		if u >= verts || v >= verts {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Edge [%d, %d] out of range for %d players", u, v, verts)})
			return
		}
		if u == v {
			continue
		}
		g.AddEdge(u, v, 1)
	}

	bmg := g.(*graph.BitMapGraph)
	players := make([]clique.CasinoPlayer, verts)
	for i, p := range req.Players {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			name = fmt.Sprintf("Jugador %02d", i+1)
		}
		role := strings.TrimSpace(p.Role)
		if role == "" {
			role = generatedVIPRoles[i%len(generatedVIPRoles)]
		}
		players[i] = clique.CasinoPlayer{
			ID:   uint32(i),
			Name: name,
			Role: role,
		}
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Mesa Personalizada"
	}
	edges := extractBitMapEdges(bmg)
	spec := clique.CasinoScenarioSpec{
		Key:         "custom-manual",
		Title:       title,
		Subtitle:    fmt.Sprintf("%d personas, %d senas, objetivo k = %d", verts, len(edges), req.K),
		Description: fmt.Sprintf("Mesa editada manualmente con %d personas y %d conexiones evaluada simultaneamente por CoreSwap, Bron-Kerbosch v1 y v2.", verts, len(edges)),
		K:           req.K,
		Graph:       bmg,
		Players:     players,
		Edges:       edges,
	}

	payload, err := buildTracePayload(c.Request.Context(), spec)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, payload)
}

type experimentTraceRequest struct {
	Mode    string  `json:"mode"` // "planted", "random", "turan", "bipartite"
	Verts   uint32  `json:"verts" binding:"required"`
	K       uint32  `json:"k" binding:"required"`
	Density float64 `json:"density"`
	Edges   uint32  `json:"edges"`
}

func buildShuffledTuran(verts, parts uint32) (*graph.BitMapGraph, error) {
	if parts < 2 {
		parts = 2
	}
	if parts > verts {
		parts = verts
	}
	g, err := graph.NewEmpty(verts, graph.BIT_MAP)
	if err != nil {
		return nil, err
	}
	perm := rand.Perm(int(verts))
	groupOf := make([]uint32, verts)
	for i, v := range perm {
		groupOf[v] = uint32(i) % parts
	}
	for u := range verts {
		for v := u + 1; v < verts; v++ {
			if groupOf[u] != groupOf[v] {
				g.AddEdge(u, v, 1)
			}
		}
	}
	return g.(*graph.BitMapGraph), nil
}

// ExperimentCliqueTrace generates scalable graphs (planted, random, Turan T(V, k-1), or bipartite)
// up to 160 vertices and evaluates CoreSwap alongside Bron–Kerbosch v1 and v2 on the exact same BitMapGraph.
func ExperimentCliqueTrace(c *gin.Context) {
	var req experimentTraceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "planted"
	}
	if req.Verts < 4 || req.Verts > 160 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid verts value. Expected an integer in [4, 160]"})
		return
	}
	if req.K < 2 || req.K > 24 || req.K > req.Verts {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid k value (%d). Expected 2 <= k <= min(24, %d)", req.K, req.Verts)})
		return
	}

	maxEdges := req.Verts * (req.Verts - 1) / 2
	var (
		bmg   *graph.BitMapGraph
		title string
		desc  string
		err   error
	)

	switch mode {
	case "turan":
		parts := req.K - 1
		if parts < 2 {
			parts = 2
		}
		bmg, err = buildShuffledTuran(req.Verts, parts)
		title = fmt.Sprintf("Trampa de Turan T(%d, %d)", req.Verts, parts)
		desc = fmt.Sprintf("Grafo extremal %d-partito denso sin %d-clique: todos los vertices sobreviven al (k-1)-core, haciendo explotar a Bron-Kerbosch mientras CoreSwap certifica NO por coloracion.", parts, req.K)
	case "bipartite":
		bmg, err = buildShuffledTuran(req.Verts, 2)
		title = fmt.Sprintf("Sala Bipartita K(%d,%d)", req.Verts/2, req.Verts-req.Verts/2)
		desc = fmt.Sprintf("Dos grupos independientes completamente cruzados (2 colores < k=%d): prueba matematica exacta por coloracion en Fase 1b.", req.K)
	case "planted", "random":
		edgesCount := req.Edges
		if edgesCount == 0 {
			density := req.Density
			if density <= 0 {
				density = 0.5
			}
			if density > 1 {
				density = 1
			}
			edgesCount = uint32(math.Round(density * float64(maxEdges)))
		}
		if edgesCount > maxEdges {
			edgesCount = maxEdges
		}
		minEdges := req.Verts
		if mode == "planted" {
			minEdges = req.K * (req.K - 1) / 2
		}
		if edgesCount < minEdges {
			edgesCount = minEdges
		}
		var g graph.Graph
		if mode == "planted" {
			g, err = creator.Clique(req.Verts, edgesCount, req.K, graph.BIT_MAP)
			title = fmt.Sprintf("Sindicato Plantado (V=%d, k=%d)", req.Verts, req.K)
			desc = fmt.Sprintf("Grafo con %d personas, %d senas y un sindicato garantizado de %d tramposos.", req.Verts, edgesCount, req.K)
		} else {
			g, err = creator.Random(req.Verts, edgesCount, graph.BIT_MAP)
			title = fmt.Sprintf("Mesa Aleatoria (V=%d, k=%d)", req.Verts, req.K)
			desc = fmt.Sprintf("Grafo aleatorio conectado con %d personas y %d senas evaluado para k=%d.", req.Verts, edgesCount, req.K)
		}
		if err == nil {
			bmg = g.(*graph.BitMapGraph)
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid mode %q. Expected: planted, random, turan or bipartite", mode)})
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	edges := extractBitMapEdges(bmg)
	spec := clique.CasinoScenarioSpec{
		Key:         "experiment-" + mode,
		Title:       title,
		Subtitle:    fmt.Sprintf("%d personas, %d senas, objetivo k = %d", req.Verts, len(edges), req.K),
		Description: desc,
		K:           req.K,
		Graph:       bmg,
		Players:     buildGeneratedPlayers(req.Verts),
		Edges:       edges,
	}

	payload, err := buildTracePayload(c.Request.Context(), spec)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, payload)
}
