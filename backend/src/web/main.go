package main

import (
	"backend/src/web/routes"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	ADDR string = ":5461"
)

func main() {
	r := gin.Default()
	r.SetTrustedProxies([]string{"0.0.0.0"})

	log.Println("Starting server...")
	// Graph creators
	r.POST("/api/graph/clique", routes.CreateCliqueGraph)
	r.POST("/api/graph/:creationStrategy", routes.CreateGraph)

	// Graph decoders
	r.PUT("/api/graph/decode/:format", routes.DecodeGraph)

	// Hamiltonian Solvers
	r.PUT("/api/graph/:graphType/hamiltonian", routes.BruteForceSolver)
	r.PUT("/api/graph/:graphType/hamiltonian/:version", routes.BruteForceSolver)

	// Clique Solvers
	r.PUT("/api/graph/:graphType/clique", routes.CliqueSolver)
	r.PUT("/api/graph/:graphType/clique/:solver", routes.CliqueSolver)
	r.GET("/api/clique/casino", routes.CasinoDemo)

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
