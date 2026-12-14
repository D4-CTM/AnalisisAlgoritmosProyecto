package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	bf "backend/lib/solvers/hamiltonian/bruteForce"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
	windowcore "backend/lib/solvers/hamiltonian/windows/core"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"

	"github.com/gin-gonic/gin"
)

func setupHamiltonianRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.PUT("/api/graph/:graphType/hamiltonian", BruteForceSolver)
	r.PUT("/api/graph/:graphType/hamiltonian/:version", BruteForceSolver)
	r.PUT("/api/graph/:graphType/hamiltonian/cycle", CycleSolver)
	r.PUT("/api/graph/:graphType/hamiltonian/cycle/:solver", CycleSolver)
	return r
}

func putGraph(r *gin.Engine, path string, g graph.Graph) *httptest.ResponseRecorder {
	body, _ := json.Marshal(g.Data())
	req := httptest.NewRequest(http.MethodPut, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCycleSolverReturnsCycle(t *testing.T) {
	r := setupHamiltonianRouter()
	// The heuristics may give up (notFound), so only solvers that always find the planted cycle are asked for it: the
	// default one, which closes a line of at most windowcore.MaxHeldKarpWindow vertices exactly, and exactWindow.
	g, err := creator.Hamiltonian(20, 40, graph.LIST)
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"/api/graph/1/hamiltonian/cycle", "/api/graph/1/hamiltonian/cycle/exactWindow"} {
		rec := putGraph(r, path, g)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", path, rec.Code, rec.Body.String())
		}

		var resp struct {
			IsHamiltonian bool     `json:"isHamiltonian"`
			Status        string   `json:"status"`
			Cycle         []uint32 `json:"cycle"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if !resp.IsHamiltonian || resp.Status != "found" {
			t.Fatalf("%s: got isHamiltonian=%v status=%q, want true found", path, resp.IsHamiltonian, resp.Status)
		}
		if len(resp.Cycle) != 20 {
			t.Fatalf("%s: cycle has %d vertices, want 20", path, len(resp.Cycle))
		}

		seen := make([]bool, 20)
		for i, v := range resp.Cycle {
			if seen[v] {
				t.Fatalf("%s: vertex %d repeated in %v", path, v, resp.Cycle)
			}
			seen[v] = true
			next := resp.Cycle[(i+1)%len(resp.Cycle)]
			if !g.HasNeighbor(v, next) {
				t.Fatalf("%s: %d-%d is not an edge", path, v, next)
			}
		}
	}
}

func TestCycleSolverRoutesDontShadowVersions(t *testing.T) {
	r := setupHamiltonianRouter()
	g, err := creator.Hamiltonian(8, 12, graph.LIST)
	if err != nil {
		t.Fatal(err)
	}

	if rec := putGraph(r, "/api/graph/1/hamiltonian/v1", g); rec.Code != http.StatusOK {
		t.Fatalf("v1 status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec := putGraph(r, "/api/graph/1/hamiltonian/cycle/nope", g); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid solver status = %d, want 400", rec.Code)
	}
}

func TestExactWindowAgreesWithBruteForce(t *testing.T) {
	for _, kind := range []graph.GraphType{graph.MATRIX, graph.LIST, graph.BIT_MAP} {
		for n := uint32(3); n <= windowcore.MaxHeldKarpWindow; n++ {
			for _, edges := range []uint32{n, n + n/2, 2 * n} {
				edges = min(edges, n*(n-1)/2)
				for _, create := range []func(uint32, uint32, graph.GraphType) (graph.Graph, error){creator.Random, creator.Hamiltonian} {
					g, err := create(n, edges, kind)
					if err != nil {
						t.Fatal(err)
					}

					want, err := bf.SolverV2(context.Background(), g)
					if err != nil {
						t.Fatal(err)
					}
					out, err := exactWindow(context.Background(), g)
					if err != nil {
						t.Fatal(err)
					}

					if got := out.Status == pathcover.Found; got != want {
						t.Fatalf("kind %d, n %d, edges %d: found %v, brute force %v", kind, n, edges, got, want)
					}
					if out.Status != pathcover.Found {
						if out.Status != pathcover.ProvenNone {
							t.Fatalf("kind %d, n %d: status %v, want provenNone", kind, n, out.Status)
						}
						continue
					}

					seen := make([]bool, n)
					for i, v := range out.Cycle {
						if seen[v] {
							t.Fatalf("kind %d, n %d: vertex %d repeated in %v", kind, n, v, out.Cycle)
						}
						seen[v] = true
						if next := out.Cycle[(i+1)%len(out.Cycle)]; !g.HasNeighbor(v, next) {
							t.Fatalf("kind %d, n %d: %d-%d is not an edge", kind, n, v, next)
						}
					}
					if uint32(len(out.Cycle)) != n {
						t.Fatalf("kind %d, n %d: cycle has %d vertices", kind, n, len(out.Cycle))
					}
				}
			}
		}
	}
}

func TestExactWindowRejectsLargeGraphs(t *testing.T) {
	r := setupHamiltonianRouter()
	g, err := creator.Hamiltonian(windowcore.MaxHeldKarpWindow+1, 40, graph.LIST)
	if err != nil {
		t.Fatal(err)
	}

	if rec := putGraph(r, "/api/graph/1/hamiltonian/cycle/exactWindow", g); rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestExactWindowCancelled(t *testing.T) {
	g, err := creator.Hamiltonian(12, 20, graph.BIT_MAP)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := exactWindow(ctx, g); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}
