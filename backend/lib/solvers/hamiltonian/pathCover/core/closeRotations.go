package core

import (
	"iter"
	"slices"
)

// CloseRotations closes a line that holds every vertex with Pósa rotations, searched exhaustively instead of one at a
// time like Rotate: breadth first over every line that rotations at either end reach, until a line's ends touch. Each
// pair of ends is searched once, so it builds at most n² lines.
//
// Function created by claude
func CloseRotations(s *State) bool {
	if len(s.Pieces) > 0 || len(s.Line) != s.N || s.N < 3 {
		return false
	}

	for l := range rotations(s, s.Line) {
		if s.HasEdge(l[0], l[len(l)-1]) {
			s.Line = l
			s.Reindex()
			s.Moved("closeRotations")
			return true
		}
	}

	return false
}

// rotations yields, breadth first, every line that Pósa rotations at either end reach from `line`, one line per pair
// of ends. The tail p_k touching p_i gives p_0 … p_i p_k … p_i+1, and the head is the mirror image. The yielded lines
// are the search's own: a caller that changes one must copy it first.
//
// Function created by claude
func rotations(s *State, line []uint32) iter.Seq[[]uint32] {
	return func(yield func([]uint32) bool) {
		seen := NewBitset(s.N * s.N)
		seen.Add(endsKey(s, line[0], line[len(line)-1]))

		// rotate queues the line `cur` with the stretch from..to reversed, unless its pair of ends was seen.
		var queue [][]uint32
		rotate := func(cur []uint32, from, to int) bool {
			head, tail := cur[0], cur[len(cur)-1]
			if from == 0 {
				head = cur[to-1]
			} else {
				tail = cur[from]
			}
			key := endsKey(s, head, tail)
			if seen.Has(key) {
				return true
			}
			seen.Add(key)

			next := slices.Clone(cur)
			slices.Reverse(next[from:to])
			queue = append(queue, next)
			return s.Tick() && yield(next)
		}

		for queue = append(queue, line); len(queue) > 0; queue = queue[1:] {
			cur := queue[0]
			queue[0] = nil
			last := len(cur) - 1
			for i := range cur {
				if i <= last-2 && s.HasEdge(cur[last], cur[i]) && !rotate(cur, i+1, last+1) {
					return
				}
				if i >= 2 && s.HasEdge(cur[0], cur[i]) && !rotate(cur, 0, i) {
					return
				}
			}
		}
	}
}

// endsKey returns the index in an n² bitset of the line whose ends are `a` and `b`, either way round.
//
// Function created by claude
func endsKey(s *State, a, b uint32) uint32 {
	return min(a, b)*uint32(s.N) + max(a, b)
}
