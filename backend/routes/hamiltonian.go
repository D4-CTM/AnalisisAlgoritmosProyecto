package routes

import (
	hamiltonian "backend/lib/Hamiltonian"
	"net/http"

	"github.com/gin-gonic/gin"
)

// `:version` picks the solver ("v1" or "v2"). Without it, hamiltonian.DEFAULT_VERSION is used.
func IsHamiltonian(c *gin.Context) {
	version := c.Param("version")
	if version == "" {
		version = hamiltonian.DEFAULT_VERSION
	}

	solve, err := hamiltonian.GetSolver(version)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	isHam, dur, err := solve(g)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"isHamiltonian": isHam,
		"version":       version,
		"duration": gin.H{
			"nanoseconds":  dur.Nanoseconds(),
			"microseconds": dur.Microseconds(),
			"milliseconds": dur.Milliseconds(),
		},
	})
}
