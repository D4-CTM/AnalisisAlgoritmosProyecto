package routes

import (
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/drawer"
	"backend/lib/structures/graphs/graph"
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

func parseGraph(c *gin.Context) (graph.Graph, error) {
	graphTypeStr := c.Param("graphType")

	graphType, err := strconv.Atoi(graphTypeStr)
	if err != nil {
		return nil, err
	}

	if graphType < int(graph.MATRIX) || graphType > int(graph.BIT_MAP) {
		return nil, fmt.Errorf("Invalid graph type received. Expected: [0,2], received: %d", graphType)
	}

	// The body is the `data` field returned by /api/graph/{random,hamiltonian}, streamed straight into the decoder.
	body := http.MaxBytesReader(c.Writer, c.Request.Body, MAX_GRAPH_BODY_BYTES)
	g, err := graph.ParseFromJson(body, graph.GraphType(graphType))
	if err != nil {
		return nil, err
	}

	// `?useBitmap=true` swaps the parsed matrix/list for an unweighted bitmap with the same connections.
	if useBitmap, _ := strconv.ParseBool(c.Query("useBitmap")); useBitmap {
		return graph.ToBitMap(g)
	}

	return g, nil
}

func ParseToMermaid(c *gin.Context) {
	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	mermaid, err := drawer.Mermaid(g)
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

// Returns the graph as a downloadable Graphviz `graph.dot` file.
func ParseToDot(c *gin.Context) {
	g, err := parseGraph(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	dot, err := drawer.Dot(g)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.Header("Content-Disposition", `attachment; filename="graph.dot"`)
	c.Data(http.StatusOK, "text/vnd.graphviz; charset=utf-8", []byte(dot))
}

// Creates a graph with the strategy named by `:creationStrategy` (see creator.GetCreator).
//
// `?type=[matrix|list|bitmap]` builds that kind directly (`dfm` is ignored). It's the only way to create a bitmap.
// Without it, the kind is picked from the density: see creator.KindByDensity.
func CreateGraph(c *gin.Context) {
	create, err := creator.GetCreator(c.Param("creationStrategy"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	typeStr, hasType := c.GetQuery("type")
	var kind graph.GraphType
	if hasType {
		if kind, err = graph.ParseGraphType(typeStr); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

			return
		}
	}

	var rhc PostCreateGraph
	if err := c.BindJSON(&rhc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	if !hasType {
		if kind, err = creator.KindByDensity(rhc.Verts, rhc.Edges, rhc.Dfm); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

			return
		}
	}

	g, err := create(rhc.Verts, rhc.Edges, kind)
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
