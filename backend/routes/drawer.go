package routes

import (
	"backend/lib/structures/graphs/drawer"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Draws the graph in the format named by `:format` (see drawer.GetFormat).
func DrawGraph(c *gin.Context) {
	format, err := drawer.GetFormat(c.Param("format"))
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

	out, err := format.Graph(g)
	sendDrawing(c, format, "graph", out, err)
}

// Responds with the drawing as a `<name>.<extension>` download in the format's content type.
// Every format is served the same way, so adding one to the drawer needs no route changes.
func sendDrawing(c *gin.Context, format drawer.Format, name, out string, err error) {
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.%s"`, name, format.Extension))
	c.Data(http.StatusOK, format.ContentType, []byte(out))
}
