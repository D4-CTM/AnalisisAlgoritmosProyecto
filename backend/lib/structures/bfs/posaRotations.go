package bfs

import "slices"

// a → b → c with c adjacent to a becomes a → c → b. A Pósa rotation with a as the pivot
func (bt *BfsTree) SimpleRotation(v uint32) bool {
	b := bt.Parent[v]
	if b == v || bt.Parent[b] == b {
		return false
	}

	return bt.PosaRotation(v, bt.Parent[b])
}

// a → b → x → y → c with c adjacent to b becomes a → b → c → y → x. If c has sons it forks, and y → x becomes a
// new branch. The stretch between b and c must be a chain
//
// bAdj: backwards adjacent
func (bt *BfsTree) PosaRotation(v, bAdj uint32) bool {
	if bt.Parent[v] == v || !slices.Contains(bt.Cross[v], bAdj) {
		return false
	}

	// path: the stretch from bAdj's son down to v. One chain with one label: a cut fork can leave an only son
	// that still heads its own branch
	path := []uint32{v}
	for u := bt.Parent[v]; u != bAdj; u = bt.Parent[u] {
		if bt.Parent[u] == u || len(bt.Sons[u]) != 1 || bt.VertBranch[u] != bt.VertBranch[v] {
			return false
		}
		path = append(path, u)
	}
	slices.Reverse(path)

	n, s := len(path), path[0]
	br, sons := bt.VertBranch[v], slices.Clone(bt.Sons[v])

	// Reverse it: each vertex hangs from the one that was below it, s ends as a leaf
	bt.Cut(s)
	for i, u := range path[:n-1] {
		bt.Parent[u] = path[i+1]
		bt.Sons[u] = bt.Sons[u][:0]
		if i > 0 {
			bt.Sons[u] = append(bt.Sons[u], path[i-1])
		}
	}
	bt.Sons[v] = append(bt.Sons[v], path[n-2])

	// Hang v from bAdj: their cross edge becomes a tree edge
	bt.DelCross(bAdj, v)
	bt.Sons[bAdj] = append(bt.Sons[bAdj], v)
	bt.Parent[v] = bAdj

	if bt.BranchHead[br] == s {
		bt.BranchHead[br] = v
	}

	// v forks: the reversed stretch and an only son that was in v's branch start their own
	if len(sons) > 0 {
		bt.SetBranch(path[n-2], bt.NewBranch(path[n-2]))
	}
	if len(sons) == 1 {
		bt.SetBranch(sons[0], bt.NewBranch(sons[0]))
	}

	return true
}
