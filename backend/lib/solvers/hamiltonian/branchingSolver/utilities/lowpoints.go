package utilities

import pathcover "backend/lib/solvers/hamiltonian/pathCover/core"

// Lowpoints is a DFS snapshot for finding cuts (Hopcroft and Tarjan): preorder numbers, tree parents, subtree sizes,
// and the lowest and second lowest preorder number each subtree reaches through its own vertices and back edges.
// The stages that need it compute it fresh and drop it, so it is never kept up to date.
type Lowpoints struct {
	// Num is each vertex's preorder number, -1 when the DFS didn't reach it.
	Num []int32
	// Order lists the vertices in preorder; a subtree is the range Order[Num[v] : Num[v]+Size[v]].
	Order []uint32
	// Parent is each vertex's parent in the DFS tree; the root is its own.
	Parent []uint32
	// Size is how many vertices each subtree holds.
	Size []int32
	// Low1 and Low2 are the lowest and second lowest preorder numbers each subtree reaches.
	Low1 []int32
	Low2 []int32
}

// NewLowpoints runs the DFS from root over the usable edges.
func NewLowpoints(s *pathcover.State, root uint32) *Lowpoints {
	lp := &Lowpoints{
		Num:    make([]int32, s.N),
		Parent: make([]uint32, s.N),
		Size:   make([]int32, s.N),
		Low1:   make([]int32, s.N),
		Low2:   make([]int32, s.N),
	}
	for v := range lp.Num {
		lp.Num[v] = -1
	}

	lp.Parent[root] = root
	lp.visit(s, root)
	return lp
}

// visit numbers v, visits its unreached neighbours as sons, and folds what they reach into v's low values.
func (lp *Lowpoints) visit(s *pathcover.State, v uint32) {
	lp.Num[v] = int32(len(lp.Order))
	lp.Order = append(lp.Order, v)
	lp.Size[v] = 1
	low := twoLowest{lp.Num[v], lp.Num[v]}

	for u := range s.Adj[v].All() {
		switch {
		case lp.Num[u] == -1:
			lp.Parent[u] = v
			lp.visit(s, u)
			lp.Size[v] += lp.Size[u]
			low.add(lp.Low1[u])
			low.add(lp.Low2[u])
		case u != lp.Parent[v] && lp.Num[u] < lp.Num[v]:
			low.add(lp.Num[u])
		}
	}

	lp.Low1[v], lp.Low2[v] = low.first, low.second
}

// twoLowest keeps the two smallest distinct values added to it. Both start as the vertex's own number, which the
// second keeps when nothing else lower comes along.
type twoLowest struct {
	first, second int32
}

// add offers x to the pair.
func (t *twoLowest) add(x int32) {
	switch {
	case x < t.first:
		t.first, t.second = x, t.first
	case x > t.first && x < t.second:
		t.second = x
	}
}

// Reached reports whether the DFS reached every vertex.
func (lp *Lowpoints) Reached() bool {
	return len(lp.Order) == len(lp.Num)
}
