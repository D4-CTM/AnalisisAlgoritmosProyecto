package routes

import (
	"backend/lib/graph"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Upper bound for graph JSON bodies, so a client can't make the server buffer an arbitrarily large payload.
const MAX_GRAPH_BODY_BYTES int64 = 32 << 20

type PostCreateGraph struct {
	Verts uint32  `json:"verts"`
	Edges uint32  `json:"edges"`
	Dfm   float32 `json:"dfm"`
}

func parseGraph(c *gin.Context) (graph.Graph, error) {
	graphTypeStr := c.Param("graphType")

	graphType, err := strconv.Atoi(graphTypeStr)
	if err != nil {
		return nil, err
	}

	if graphType != int(graph.MATRIX) && graphType != int(graph.LIST) {
		return nil, fmt.Errorf("Invalid graph type received. Expected: [0,1], received: %d", graphType)
	}

	// The body is the `data` field returned by /api/graph/{random,hamiltonian}, streamed straight into the decoder.
	body := http.MaxBytesReader(c.Writer, c.Request.Body, MAX_GRAPH_BODY_BYTES)
	g, err := graph.ParseFromJson(body, graph.GraphType(graphType))
	if err != nil {
		return nil, err
	}

	return g, nil
}

func ParseToMermaid(c *gin.Context) {
	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	mermaid, err := g.ToMermaid()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"mermaid": mermaid,
	})
}

// Returns the graph as a downloadable Graphviz `graph.dot` file.
func ParseToDot(c *gin.Context) {
	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	dot, err := g.ToDot()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.Header("Content-Disposition", `attachment; filename="graph.dot"`)
	c.Data(http.StatusOK, "text/vnd.graphviz; charset=utf-8", []byte(dot))
}

// Shared handler body: binds the request and responds with the graph built by `create`.
func createGraph(c *gin.Context, create func(vertices, edges uint32, dfm float32) (graph.Graph, error)) {
	var rhc PostCreateGraph
	if err := c.BindJSON(&rhc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	g, err := create(rhc.Verts, rhc.Edges, rhc.Dfm)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"kind": g.Kind(),
		"data": g.Data(),
	})
}

// Creates a graph that is guaranteed to have a Hamiltonian cycle.
func CreateHamiltonianGraph(c *gin.Context) {
	createGraph(c, graph.CreateHamiltonianGraph)
}

// Creates a random graph with no isolated vertices and no Hamiltonian guarantee.
func CreateRandomGraph(c *gin.Context) {
	createGraph(c, graph.CreateRandomGraph)
}
