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
