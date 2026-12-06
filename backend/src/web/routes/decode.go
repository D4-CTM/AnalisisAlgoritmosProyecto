package routes

import (
	"backend/lib/structures/graphs/decoders"
	"backend/lib/structures/graphs/graph"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Decodes the request body, a graph in the format named by `:format` (see decoders.GetDecoder), into the
// structure named by `?output=` ("matrix", "list" or "bitmap", the default). Responds like CreateGraph, so the
// result can be sent to every endpoint that takes a graph.
func DecodeGraph(c *gin.Context) {
	decode, err := decoders.GetDecoder(c.Param("format"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	kind, err := graph.ParseGraphType(c.DefaultQuery("output", "bitmap"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	g, err := decode(http.MaxBytesReader(c.Writer, c.Request.Body, MAX_GRAPH_BODY_BYTES), kind)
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
