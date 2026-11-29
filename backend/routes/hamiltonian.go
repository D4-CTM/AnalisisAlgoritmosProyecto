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

	isHam, err := hamiltonian.Solver(g)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}
	c.JSON(http.StatusNotImplemented, gin.H{
		"isHamiltonian": isHam,
	})
}
