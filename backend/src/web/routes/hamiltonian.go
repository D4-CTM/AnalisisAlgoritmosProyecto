package routes

import (
	"backend/lib/solvers"
	bf "backend/lib/solvers/hamiltonian/bruteForce"
	"net/http"

	"github.com/gin-gonic/gin"
)

// `:version` picks the solver ("v1" or "v2"). Without it, hamiltonian.DEFAULT_VERSION is used.
func BruteForceSolver(c *gin.Context) {
	version := c.Param("version")
	if version == "" {
		version = bf.DEFAULT_VERSION
	}

	solve, err := bf.GetSolver(version)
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

	isHam, dur, err := solvers.ExecuteSolver(c.Request.Context(), solve, g)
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
