package main

import (
	"backend/routes"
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
	r.POST("/api/graph/hamiltonian", routes.CreateHamiltonianGraph)
	r.POST("/api/graph/random", routes.CreateRandomGraph)

	// Hamiltonian Solvers
	r.PUT("/api/graph/:graphType/hamiltonian", routes.BruteForceSolver)
	r.PUT("/api/graph/:graphType/hamiltonian/:version", routes.BruteForceSolver)

	// To graphic representation
	r.PUT("/api/graph/:graphType/mermaid", routes.ParseToMermaid)
	r.PUT("/api/graph/:graphType/dot", routes.ParseToDot)

	r.PUT("/api/graph/:graphType/bfs/mermaid", routes.BfsToMermaid)
	r.PUT("/api/graph/:graphType/bfs/dot", routes.BfsToDot)

	// Placeholders
	r.GET("/api/alg/2", routes.Algorithm_2)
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
