package graph

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
)

type Node struct {
	Visited bool
	Weight float32
}

func randF32(zeroes int) float32{
	return float32(math.Pow10(zeroes)) * rand.Float32()
}

type GrapType uint8

const (
	MATRIX GrapType = iota
	LIST
)

type Graph interface{
	// Returns amount of vertices present in the graph
	Vertices() uint32
	// Returns amount of edges present in the graph
	Edges() uint32
	// Returns underlying structure used to represent the graph
	Data() any
	// Returns the implementation type: Matrix or List
	Kind() GrapType
}

// vertices: Amount of vertices the resulting graph will have.
//
// edges: Amount of edges the resulting graph will have.
//
// dfm (Density For Matrix): If graph's density > `d` it will implement an AdjacencyMatrix instead of a AdjacencyList under the hood.
func CreateGraph(vertices, edges uint32, dfm float32) (Graph, error) {
	if dfm < 0 {
		return nil, fmt.Errorf("The dfm (Density For Matrix) value must be great or equal to 0");
	}

	if vertices > edges {
		return nil, fmt.Errorf("The amount of edges must be great or equal to the amount of nodes");
	}

	if edges > (vertices*(vertices-1))/2 {
		return nil, fmt.Errorf("There are more edges than")
	}

	density := float32(2*edges)/float32(vertices*(vertices-1))
	log.Printf("Density: %f", density)
	if float32(2*edges)/float32(vertices*(vertices-1)) > dfm {
		return createRandomAdjacencyMatrix(vertices, edges) 
	}

	return createRandomAdjacencyList(vertices, edges) 
}
