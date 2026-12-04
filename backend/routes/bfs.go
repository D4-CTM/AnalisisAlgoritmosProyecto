package routes

import (
	"backend/lib/structures/bfs"
	"backend/lib/structures/graphs/drawer"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Builds the BFS tree of the request's graph, starting at `?root=` (defaults to vertex 0).
func parseBfsTree(c *gin.Context) (*bfs.BfsTree, error) {
	root := uint64(0)
	if rootStr, ok := c.GetQuery("root"); ok {
		var err error
		if root, err = strconv.ParseUint(rootStr, 10, 32); err != nil {
			return nil, fmt.Errorf("Invalid root %q: expected a vertex index", rootStr)
		}
	}

	g, err := parseGraph(c)
	if err != nil {
		return nil, err
	}

	// No degree requirement and disconnected graphs are allowed: unreached vertices are simply left out of the tree.
	return bfs.CreateBfsTree(g, uint32(root), -1, false)
}

// Returns the BFS tree of the graph as a downloadable Graphviz `bfs.dot` file.
func BfsToDot(c *gin.Context) {
	bt, err := parseBfsTree(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	dot, err := drawer.BfsDot(bt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.Header("Content-Disposition", `attachment; filename="bfs.dot"`)
	c.Data(http.StatusOK, "text/vnd.graphviz; charset=utf-8", []byte(dot))
}

// Returns the BFS tree of the graph as a Mermaid flowchart.
func BfsToMermaid(c *gin.Context) {
	bt, err := parseBfsTree(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	mermaid, err := drawer.BfsMermaid(bt)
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
