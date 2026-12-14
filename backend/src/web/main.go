package main

import (
	"backend/src/web/routes"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	ADDR string = ":5461"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func main() {
	r := gin.Default()
	r.SetTrustedProxies([]string{"0.0.0.0"})
	r.Use(corsMiddleware())

	log.Println("Starting server...")
	// Graph creators
	r.POST("/api/graph/clique", routes.CreateCliqueGraph)
	r.POST("/api/graph/:creationStrategy", routes.CreateGraph)

	// Graph decoders
	r.PUT("/api/graph/decode/:format", routes.DecodeGraph)

	// Hamiltonian Solvers
	r.PUT("/api/graph/:graphType/hamiltonian", routes.BruteForceSolver)
	r.PUT("/api/graph/:graphType/hamiltonian/:version", routes.BruteForceSolver)
	r.PUT("/api/graph/:graphType/hamiltonian/cycle", routes.CycleSolver)
	r.PUT("/api/graph/:graphType/hamiltonian/cycle/:solver", routes.CycleSolver)

	// Clique Solvers
	r.PUT("/api/graph/:graphType/clique", routes.CliqueSolver)
	r.PUT("/api/graph/:graphType/clique/:solver", routes.CliqueSolver)
	r.GET("/api/clique/casino", routes.CasinoDemo)
	r.GET("/api/clique/casino/trace", routes.CasinoTrace)
	r.POST("/api/clique/trace", routes.CustomCliqueTrace)
	r.POST("/api/clique/custom", routes.CustomGraphCliqueTrace)
	r.POST("/api/clique/experiment", routes.ExperimentCliqueTrace)

	// Pair betting
	r.POST("/api/pairBetting/profitable", routes.CreateProfitableBets)
	r.POST("/api/pairBetting/:creationStrategy", routes.CreatePairBets)
	r.PUT("/api/pairBetting/solve/:solver", routes.PairBettingSolver)
	r.PUT("/api/pairBetting/solve/:solver/:version", routes.PairBettingSolver)

	// To graphic representation
	r.PUT("/api/graph/:graphType/drawer/:format", routes.DrawGraph)
	r.PUT("/api/graph/:graphType/bfs/drawer/:format", routes.DrawBfsTree)

	// Placeholders
	r.GET("/api/alg/3", routes.Algorithm_3)

	go func() {
		log.Printf("Server running at: http://localhost%s\n", ADDR)
		if err := r.Run(ADDR); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	_, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownRelease()
}
