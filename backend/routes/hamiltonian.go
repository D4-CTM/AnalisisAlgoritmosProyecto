package routes

import (
	hamiltonian "backend/lib/Hamiltonian"
	"net/http"

	"github.com/gin-gonic/gin"
)

func IsHamiltonian(c *gin.Context) {
	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	isHam, dur, err := hamiltonian.Solver(g)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"isHamiltonian": isHam,
		"duration": gin.H{
			"nanoseconds":  dur.Nanoseconds(),
			"microseconds": dur.Microseconds(),
			"milliseconds": dur.Milliseconds(),
		},
	})
}
