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

func ParseToMermaid(c *gin.Context) {
	graphTypeStr := c.Param("graphType")

	graphType, err := strconv.Atoi(graphTypeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	if graphType != int(graph.MATRIX) && graphType != int(graph.LIST) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid graph type received. Expected: [0,1], received: %d", graphType),
		})

		return
	}

	// The body is the `data` field returned by /api/graph, streamed straight into the decoder.
	body := http.MaxBytesReader(c.Writer, c.Request.Body, MAX_GRAPH_BODY_BYTES)
	g, err := graph.ParseFromJson(body, graph.GraphType(graphType))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"mermaid": g.ToMermaid(),
	})
}

func CreateGraph(c *gin.Context) {
	var rhc PostCreateGraph
	if err := c.BindJSON(&rhc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	g, err := graph.CreateGraph(rhc.Verts, rhc.Edges, float32(rhc.Dfm))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"kind": g.Kind(),
		"data": g.Data(),
	})
}
