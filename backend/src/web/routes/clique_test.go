package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupCliqueRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/graph/clique", CreateCliqueGraph)
	r.PUT("/api/graph/:graphType/clique", CliqueSolver)
	r.PUT("/api/graph/:graphType/clique/:solver", CliqueSolver)
	r.GET("/api/clique/casino", CasinoDemo)
	r.GET("/api/clique/casino/trace", CasinoTrace)
	r.POST("/api/clique/trace", CustomCliqueTrace)
	r.POST("/api/clique/custom", CustomGraphCliqueTrace)
	r.POST("/api/clique/experiment", ExperimentCliqueTrace)
	return r
}

func TestCliqueEndpoints(t *testing.T) {
	r := setupCliqueRouter()

	// 1. Create a planted 4-clique graph as adjacency list.
	req := httptest.NewRequest(http.MethodPost, "/api/graph/clique?type=list",
		bytes.NewBufferString(`{"verts": 8, "edges": 14, "k": 4}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/graph/clique status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var created struct {
		Kind int             `json:"kind"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	// 2. Solve with coreSwap and bk2 on the created graph.
	for _, solver := range []string{"coreSwap", "bk2"} {
		solveReq := httptest.NewRequest(http.MethodPut, "/api/graph/1/clique/"+solver+"?k=4",
			bytes.NewReader(created.Data))
		solveReq.Header.Set("Content-Type", "application/json")
		solveRec := httptest.NewRecorder()
		r.ServeHTTP(solveRec, solveReq)
		if solveRec.Code != http.StatusOK {
			t.Fatalf("PUT clique/%s status = %d, body = %s", solver, solveRec.Code, solveRec.Body.String())
		}

		var resp struct {
			HasClique bool     `json:"hasClique"`
			Clique    []uint32 `json:"clique"`
		}
		if err := json.Unmarshal(solveRec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if !resp.HasClique || len(resp.Clique) != 4 {
			t.Fatalf("solver %s: got hasClique=%v len=%d, want true len=4", solver, resp.HasClique, len(resp.Clique))
		}
	}

	// 3. Casino VIP demo endpoint.
	demoReq := httptest.NewRequest(http.MethodGet, "/api/clique/casino?solver=coreSwap", nil)
	demoRec := httptest.NewRecorder()
	r.ServeHTTP(demoRec, demoReq)
	if demoRec.Code != http.StatusOK {
		t.Fatalf("GET /api/clique/casino status = %d, body = %s", demoRec.Code, demoRec.Body.String())
	}

	var demo struct {
		HasClique bool     `json:"hasClique"`
		Clique    []uint32 `json:"clique"`
		Players   []any    `json:"players"`
	}
	if err := json.Unmarshal(demoRec.Body.Bytes(), &demo); err != nil {
		t.Fatal(err)
	}
	if !demo.HasClique || len(demo.Clique) != 5 || len(demo.Players) != 18 {
		t.Fatalf("unexpected casino demo response: %+v", demo)
	}
}

func TestCasinoTraceEndpoint(t *testing.T) {
	r := setupCliqueRouter()

	cases := []struct {
		query       string
		wantKey     string
		wantPlayers int
		wantFound   bool
		wantPhase   string
	}{
		{"", "vip", 18, true, "greedy"},
		{"?scenario=vip", "vip", 18, true, "greedy"},
		{"?scenario=trap", "trap", 16, true, "repair"},
		{"?scenario=clean", "clean", 10, false, "coloring"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/clique/casino/trace"+tc.query, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/clique/casino/trace%s status = %d, body = %s", tc.query, rec.Code, rec.Body.String())
		}

		var resp traceResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal %s: %v", tc.query, err)
		}
		if resp.Scenario != tc.wantKey || len(resp.Players) != tc.wantPlayers {
			t.Fatalf("%s: got scenario=%q players=%d, want %q/%d", tc.query, resp.Scenario, len(resp.Players), tc.wantKey, tc.wantPlayers)
		}
		if resp.Trace.Found != tc.wantFound || resp.Trace.Phase != tc.wantPhase {
			t.Fatalf("%s: got found=%v phase=%q, want %v/%q", tc.query, resp.Trace.Found, resp.Trace.Phase, tc.wantFound, tc.wantPhase)
		}
		if resp.Comparison.CoreSwap.HasClique != tc.wantFound ||
			resp.Comparison.BK.HasClique != tc.wantFound ||
			resp.Comparison.BK2.HasClique != tc.wantFound {
			t.Fatalf("%s: solver comparison mismatch: %+v", tc.query, resp.Comparison)
		}
		if tc.wantKey == "trap" && len(resp.Trace.RepairSteps) == 0 {
			t.Fatalf("trap scenario must contain >= 1 repair step")
		}
	}

	// Unknown scenario returns 400.
	badReq := httptest.NewRequest(http.MethodGet, "/api/clique/casino/trace?scenario=unknown", nil)
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("unknown scenario status = %d, want 400", badRec.Code)
	}
}

func TestCustomCliqueTraceEndpoint(t *testing.T) {
	r := setupCliqueRouter()

	// 1. Planted clique table with valid parameters.
	req := httptest.NewRequest(http.MethodPost, "/api/clique/trace",
		bytes.NewBufferString(`{"verts": 16, "edges": 52, "k": 5, "planted": true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/clique/trace planted status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var plantedResp traceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &plantedResp); err != nil {
		t.Fatal(err)
	}
	if plantedResp.Scenario != "custom" || len(plantedResp.Players) != 16 || len(plantedResp.Edges) != 52 || plantedResp.K != 5 {
		t.Fatalf("unexpected planted metadata: scenario=%q players=%d edges=%d k=%d",
			plantedResp.Scenario, len(plantedResp.Players), len(plantedResp.Edges), plantedResp.K)
	}
	if !plantedResp.Comparison.BK2.HasClique || len(plantedResp.Comparison.BK2.Clique) != 5 {
		t.Fatalf("planted table should have 5-clique via bk2: %+v", plantedResp.Comparison.BK2)
	}
	if plantedResp.Players[0].Name != "Player 01" || plantedResp.Players[15].Name != "Player 16" {
		t.Fatalf("unexpected generated player names: %q .. %q", plantedResp.Players[0].Name, plantedResp.Players[15].Name)
	}

	// 2. Auto-clamp minimum edges on planted and random tables.
	clampReq := httptest.NewRequest(http.MethodPost, "/api/clique/trace",
		bytes.NewBufferString(`{"verts": 10, "edges": 2, "k": 4, "planted": true}`))
	clampReq.Header.Set("Content-Type", "application/json")
	clampRec := httptest.NewRecorder()
	r.ServeHTTP(clampRec, clampReq)
	if clampRec.Code != http.StatusOK {
		t.Fatalf("POST /api/clique/trace clamp planted status = %d, body = %s", clampRec.Code, clampRec.Body.String())
	}
	var clampResp traceResponse
	if err := json.Unmarshal(clampRec.Body.Bytes(), &clampResp); err != nil {
		t.Fatal(err)
	}
	if len(clampResp.Edges) != 6 {
		t.Fatalf("clamped planted edges = %d, want 6 (4*3/2)", len(clampResp.Edges))
	}

	randReq := httptest.NewRequest(http.MethodPost, "/api/clique/trace",
		bytes.NewBufferString(`{"verts": 10, "edges": 3, "k": 4, "planted": false}`))
	randReq.Header.Set("Content-Type", "application/json")
	randRec := httptest.NewRecorder()
	r.ServeHTTP(randRec, randReq)
	if randRec.Code != http.StatusOK {
		t.Fatalf("POST /api/clique/trace clamp random status = %d, body = %s", randRec.Code, randRec.Body.String())
	}
	var randResp traceResponse
	if err := json.Unmarshal(randRec.Body.Bytes(), &randResp); err != nil {
		t.Fatal(err)
	}
	if len(randResp.Edges) != 10 {
		t.Fatalf("clamped random edges = %d, want 10 (verts)", len(randResp.Edges))
	}

	// 3. Invalid inputs return 400.
	badPayloads := []string{
		`{"verts": 5, "edges": 10, "k": 3, "planted": true}`,
		`{"verts": 31, "edges": 50, "k": 4, "planted": true}`,
		`{"verts": 10, "edges": 20, "k": 2, "planted": true}`,
		`{"verts": 10, "edges": 20, "k": 9, "planted": true}`,
		`{"verts": 6, "edges": 10, "k": 7, "planted": true}`,
		`{"verts": 8, "edges": 29, "k": 4, "planted": true}`,
	}
	for _, body := range badPayloads {
		bReq := httptest.NewRequest(http.MethodPost, "/api/clique/trace", bytes.NewBufferString(body))
		bReq.Header.Set("Content-Type", "application/json")
		bRec := httptest.NewRecorder()
		r.ServeHTTP(bRec, bReq)
		if bRec.Code != http.StatusBadRequest {
			t.Fatalf("payload %s: status = %d, want 400", body, bRec.Code)
		}
	}
}

func TestCustomGraphAndExperimentEndpoints(t *testing.T) {
	r := setupCliqueRouter()

	// 1. Custom graph with named people and an explicit 4-clique {0, 1, 2, 3}.
	customBody := `{
		"title": "Mesa de Daniel",
		"k": 4,
		"players": [
			{"name": "Daniel", "role": "Poker Pro"},
			{"name": "Josh", "role": "High Roller"},
			{"name": "Omar", "role": "Blackjack VIP"},
			{"name": "Ana", "role": "Roulette VIP"},
			{"name": "Carlos", "role": "Floor Guest"}
		],
		"edges": [[0,1],[0,2],[0,3],[1,2],[1,3],[2,3],[3,4]]
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/clique/custom", bytes.NewBufferString(customBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/clique/custom status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var customResp traceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &customResp); err != nil {
		t.Fatal(err)
	}
	if customResp.Players[0].Name != "Daniel" || len(customResp.Players) != 5 || len(customResp.Edges) != 7 {
		t.Fatalf("unexpected custom graph response: players=%d edges=%d first=%q", len(customResp.Players), len(customResp.Edges), customResp.Players[0].Name)
	}
	if !customResp.Trace.Found || !customResp.Comparison.BK.HasClique || !customResp.Comparison.BK2.HasClique {
		t.Fatalf("all solvers should find the 4-clique: %+v", customResp.Comparison)
	}
	if customResp.Comparison.BK.Metrics == nil || customResp.Comparison.BK.Metrics.RecursiveCalls == 0 {
		t.Fatalf("expected BK inspect metrics to be populated: %+v", customResp.Comparison.BK.Metrics)
	}

	// 2. Turan experiment: T(24, 5) searching for k=6 has NO 6-clique, proven by coloring in CoreSwap.
	turanReq := httptest.NewRequest(http.MethodPost, "/api/clique/experiment",
		bytes.NewBufferString(`{"mode": "turan", "verts": 24, "k": 6}`))
	turanReq.Header.Set("Content-Type", "application/json")
	turanRec := httptest.NewRecorder()
	r.ServeHTTP(turanRec, turanReq)
	if turanRec.Code != http.StatusOK {
		t.Fatalf("POST /api/clique/experiment turan status = %d, body = %s", turanRec.Code, turanRec.Body.String())
	}

	var turanResp traceResponse
	if err := json.Unmarshal(turanRec.Body.Bytes(), &turanResp); err != nil {
		t.Fatal(err)
	}
	if turanResp.Trace.Found || turanResp.Trace.Phase != "coloring" || turanResp.Trace.ColorsUsed >= 6 {
		t.Fatalf("expected CoreSwap coloring proof on Turan T(24,5): found=%v phase=%q colors=%d",
			turanResp.Trace.Found, turanResp.Trace.Phase, turanResp.Trace.ColorsUsed)
	}
	if turanResp.Comparison.BK.HasClique || turanResp.Comparison.BK2.HasClique {
		t.Fatalf("BK must agree Turan T(24,5) has no 6-clique: %+v", turanResp.Comparison)
	}
	if turanResp.Comparison.BK.Metrics == nil || turanResp.Comparison.BK.Metrics.RecursiveCalls < 10 {
		t.Fatalf("expected BK to branch heavily on Turan T(24,5): %+v", turanResp.Comparison.BK.Metrics)
	}
}
