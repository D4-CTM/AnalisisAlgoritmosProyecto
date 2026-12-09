package branchshift

import (
	"backend/lib/structures/dfs"
	"backend/lib/structures/graphs/creator"
	"backend/lib/structures/graphs/graph"
	"context"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkCover fails unless the lines of `c` hold every vertex exactly once, step along edges only, and agree with
// owner and pos.
func checkCover(t *testing.T, c *cover) {
	t.Helper()
	seen := make([]bool, len(c.adj))
	for i, line := range c.lines {
		for k, v := range line {
			if seen[v] {
				t.Fatalf("vertex %d is on two lines", v)
			}
			seen[v] = true
			if c.owner[v] != i || c.pos[v] != k {
				t.Fatalf("vertex %d: owner %d pos %d, but it's at %d on line %d", v, c.owner[v], c.pos[v], k, i)
			}
			if k > 0 && !c.edge(line[k-1], v) {
				t.Fatalf("line %v steps along the non-edge %d-%d", line, line[k-1], v)
			}
		}
	}
	for v, ok := range seen {
		if !ok {
			t.Fatalf("vertex %d is on no line", v)
		}
	}
}

// coverOf builds a cover straight from `lines` over the graph with `edges`.
func coverOf(n int, edges [][2]uint32, lines [][]uint32) *cover {
	c := &cover{adj: make([][]uint32, n), owner: make([]int, n), pos: make([]int, n)}
	for _, e := range edges {
		c.adj[e[0]] = append(c.adj[e[0]], e[1])
		c.adj[e[1]] = append(c.adj[e[1]], e[0])
	}
	for _, line := range lines {
		c.add(line)
	}
	return c
}

// a → b → c → d and e → f → g, with e ~ a and g ~ b: e f g goes in between a and b. a … g are 0 … 6.
// a ~ c too, so a-b isn't forced (a degree-2 a would force it, and the insert would be refused).
func TestInsertWholeLine(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {4, 5}, {5, 6}, {4, 0}, {6, 1}, {0, 2}}
	c := coverOf(7, edges, [][]uint32{{0, 1, 2, 3}, {4, 5, 6}})

	if !c.tryInsert(1) {
		t.Fatal("tryInsert refused")
	}
	checkCover(t, c)
	if c.count() != 1 || !slices.Equal(c.lines[0], []uint32{0, 4, 5, 6, 1, 2, 3}) {
		t.Errorf("lines %v, want [[0 4 5 6 1 2 3]]", c.lines)
	}
}

// a → b → c → d and e → f → g, with e ~ a only: the ends touch, so g f e a b c d.
func TestJoinAtHead(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {4, 5}, {5, 6}, {4, 0}}
	c := coverOf(7, edges, [][]uint32{{0, 1, 2, 3}, {4, 5, 6}})

	if !c.tryJoin(0) {
		t.Fatal("tryJoin refused")
	}
	checkCover(t, c)
	if c.count() != 1 || !slices.Equal(c.lines[0], []uint32{3, 2, 1, 0, 4, 5, 6}) {
		t.Errorf("lines %v, want [[3 2 1 0 4 5 6]]", c.lines)
	}
}

// The P stage keeps the cover valid on random graphs, whatever it merges, and never shortens the longest line.
func TestPStageKeepsCover(t *testing.T) {
	for i := range 500 {
		n := uint32(5 + i%20)
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(2*n))), n*(n-1)/2), graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}
		d, err := dfs.RunWarnsdorff(g, 0, -1)
		if err != nil {
			t.Fatal(err)
		}
		if uint32(len(d.Order)) < n {
			continue
		}

		c := newCover(d)
		checkCover(t, c)
		before := len(c.lines[c.longest()])
		if _, err := c.pStage(context.Background()); err != nil {
			t.Fatal(err)
		}
		checkCover(t, c)
		if after := len(c.lines[c.longest()]); after < before {
			t.Fatalf("graph %d: the longest line went from %d to %d vertices", i, before, after)
		}
	}
}

// The line 0 1 2 3 4 5 holds every vertex but 5 doesn't touch 0. With 3 ~ 5 and 4 ~ 0, the seam window rewires the
// tail 3 4 5 to 3 5 4, which ends next to 0.
func TestCloseSeam(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {3, 5}, {4, 0}}
	c := coverOf(6, edges, [][]uint32{{0, 1, 2, 3, 4, 5}})

	closed, err := c.closeSeam(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !closed {
		t.Fatal("closeSeam didn't close it")
	}
	checkCover(t, c)
	line := c.lines[0]
	if len(line) != 6 || !c.edge(line[0], line[5]) {
		t.Errorf("line %v doesn't close", line)
	}
}

// solve keeps the cover valid on random graphs, and when it reports a cycle, the line holds every vertex and its ends
// touch.
func TestSolveKeepsCover(t *testing.T) {
	for i := range 500 {
		n := uint32(5 + i%20)
		g, err := creator.Random(n, min(n+uint32(rand.IntN(int(2*n))), n*(n-1)/2), graph.BIT_MAP)
		if err != nil {
			t.Fatal(err)
		}
		d, err := dfs.RunWarnsdorff(g, 0, -1)
		if err != nil {
			t.Fatal(err)
		}
		if uint32(len(d.Order)) < n {
			continue
		}

		c := newCover(d)
		closed, err := c.solve(context.Background(), true)
		if err != nil {
			t.Fatal(err)
		}
		checkCover(t, c)
		if closed {
			line := c.lines[c.longest()]
			if uint32(len(line)) != n || !c.edge(line[0], line[len(line)-1]) {
				t.Fatalf("graph %d: solve says closed, line %v", i, line)
			}
		}
	}
}

// The line 0 1 2 3 4 5 holds every vertex and 5 doesn't touch 0. The tail can't rotate (5's only other neighbour, 1,
// isn't on its side), but the head can: 0 ~ 2 makes 1 0 2 3 4 5, and 1 ~ 5 closes it.
func TestCloseByRotations(t *testing.T) {
	edges := [][2]uint32{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {0, 2}, {1, 5}}
	c := coverOf(6, edges, [][]uint32{{0, 1, 2, 3, 4, 5}})

	closed, err := c.closeByRotations(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !closed {
		t.Fatal("closeByRotations didn't close it")
	}
	checkCover(t, c)
	line := c.lines[0]
	if len(line) != 6 || !c.edge(line[0], line[5]) {
		t.Errorf("line %v doesn't close", line)
	}
}
