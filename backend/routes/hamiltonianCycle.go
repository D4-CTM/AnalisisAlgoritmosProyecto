package routes

import (
	"backend/lib/graph"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RequestHamiltonianCycle struct {
	Verts uint32  `json:"verts"`
	Edges uint32  `json:"edges"`
	Dfm   float32 `json:"dfm"`
}

func HamiltonianCycle(c *gin.Context) {
	var rhc RequestHamiltonianCycle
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
		"Kind": g.Kind(),
		"Data": g.Data(),
	})
}
