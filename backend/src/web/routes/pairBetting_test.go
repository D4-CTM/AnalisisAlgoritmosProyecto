package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	pb "backend/lib/structures/pairBets"

	"github.com/gin-gonic/gin"
)

func setupPairBettingRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/pairBetting/profitable", CreateProfitableBets)
	r.POST("/api/pairBetting/:creationStrategy", CreatePairBets)
	r.PUT("/api/pairBetting/solve/:solver", PairBettingSolver)
	r.PUT("/api/pairBetting/solve/:solver/:version", PairBettingSolver)
	return r
}

func serve(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

type betsSolveResponse struct {
	Profitable bool     `json:"profitable"`
	Target     float64  `json:"target"`
	Accepted   []uint32 `json:"accepted"`
	Solver     string   `json:"solver"`
	Version    string   `json:"version"`
}

func TestPairBettingCreate(t *testing.T) {
	r := setupPairBettingRouter()

	for _, path := range []string{"/api/pairBetting/random", "/api/pairBetting/profitable"} {
		rec := serve(r, http.MethodPost, path, `{"candidates": 4, "orders": 9, "target": 1}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST %s status = %d, body = %s", path, rec.Code, rec.Body.String())
		}

		var inst pb.Instance
		if err := json.Unmarshal(rec.Body.Bytes(), &inst); err != nil {
			t.Fatal(err)
		}
		if inst.Candidates != 4 || len(inst.Orders) != 9 {
			t.Fatalf("POST %s: got (%d, %d), want (4, 9)", path, inst.Candidates, len(inst.Orders))
		}
	}
}

func TestPairBettingSolve(t *testing.T) {
	r := setupPairBettingRouter()

	rec := serve(r, http.MethodPost, "/api/pairBetting/profitable", `{"candidates": 4, "orders": 10, "target": 2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST profitable status = %d, body = %s", rec.Code, rec.Body.String())
	}
	inst := rec.Body.String()

	for _, path := range []string{
		"/api/pairBetting/solve/bruteForce?target=2",
		"/api/pairBetting/solve/bruteForce/v1?target=2",
		"/api/pairBetting/solve/cycleGreedy?target=2",
	} {
		rec := serve(r, http.MethodPut, path, inst)
		if rec.Code != http.StatusOK {
			t.Fatalf("PUT %s status = %d, body = %s", path, rec.Code, rec.Body.String())
		}

		var resp betsSolveResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Version != "v1" || resp.Target != 2 || resp.Accepted == nil {
			t.Fatalf("PUT %s: unexpected response %+v", path, resp)
		}
		if resp.Profitable != (len(resp.Accepted) > 0) {
			t.Fatalf("PUT %s: profitable=%v with %d accepted orders", path, resp.Profitable, len(resp.Accepted))
		}
		if resp.Solver == "bruteForce" && !resp.Profitable {
			t.Fatalf("PUT %s: bruteForce missed the planted solution", path)
		}
	}
}

func TestPairBettingDefaultTarget(t *testing.T) {
	r := setupPairBettingRouter()

	// "a before b" and "b before a": one of them always loses, so 10 units at 0.9 leave 18 - 10 = 8.
	cycle := `{"candidates": 2, "orders": [
		{"first": 0, "second": 1, "price": 0.9, "quantity": 10},
		{"first": 1, "second": 0, "price": 0.9, "quantity": 10}]}`

	rec := serve(r, http.MethodPut, "/api/pairBetting/solve/bruteForce", cycle)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var resp betsSolveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Profitable || resp.Target != DEFAULT_BET_TARGET || len(resp.Accepted) != 2 {
		t.Fatalf("unexpected response %+v", resp)
	}
}

func TestPairBettingBadRequests(t *testing.T) {
	r := setupPairBettingRouter()
	valid := `{"candidates": 3, "orders": [{"first": 0, "second": 1, "price": 0.5, "quantity": 1}]}`

	cases := []struct {
		name, method, path, body string
	}{
		{"unknown strategy", http.MethodPost, "/api/pairBetting/nope", `{"candidates": 3, "orders": 4}`},
		{"one candidate", http.MethodPost, "/api/pairBetting/random", `{"candidates": 1, "orders": 4}`},
		{"too many orders", http.MethodPost, "/api/pairBetting/random", `{"candidates": 3, "orders": 70000}`},
		{"profitable without target", http.MethodPost, "/api/pairBetting/profitable", `{"candidates": 3, "orders": 4}`},
		{"unknown solver", http.MethodPut, "/api/pairBetting/solve/nope", valid},
		{"unknown version", http.MethodPut, "/api/pairBetting/solve/bruteForce/v9", valid},
		{"non-numeric target", http.MethodPut, "/api/pairBetting/solve/bruteForce?target=abc", valid},
		{"zero target", http.MethodPut, "/api/pairBetting/solve/cycleGreedy?target=0", valid},
		{"invalid instance", http.MethodPut, "/api/pairBetting/solve/bruteForce", `{"candidates": 3, "orders": [{"first": 0, "second": 0, "price": 0.5, "quantity": 1}]}`},
		{"malformed body", http.MethodPut, "/api/pairBetting/solve/bruteForce", `{`},
	}

	for _, tc := range cases {
		rec := serve(r, tc.method, tc.path, tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400 (body = %s)", tc.name, rec.Code, rec.Body.String())
		}
	}
}
