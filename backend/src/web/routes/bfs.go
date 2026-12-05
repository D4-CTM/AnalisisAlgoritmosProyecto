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

// Draws the BFS tree of the graph in the format named by `:format` (see drawer.GetFormat).
func DrawBfsTree(c *gin.Context) {
	format, err := drawer.GetFormat(c.Param("format"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	bt, err := parseBfsTree(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	out, err := format.Bfs(bt)
	sendDrawing(c, format, "bfs", out, err)
}
