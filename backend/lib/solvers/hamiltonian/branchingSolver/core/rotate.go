package core

import pathcover "backend/lib/solvers/hamiltonian/pathCover/core"

// rotate makes one Pósa rotation at either end of the line. At the tail: the tail touches the line vertex Line[i], so
// reversing Line[i+1..last] keeps every vertex on the line and makes Line[i+1] the new tail. The head is the mirror
// image. It never moves to an end the line has had since it last grew, so it runs out after at most n rotations per
// line length, and it prefers a new end that can extend (it touches a vertex off the line) or close (the line is
// complete and it touches the other end). Candidates go tail first, each end's pivots in label order.
func rotate(s *pathcover.State) bool {
	last := len(s.Line) - 1
	if last < 2 {
		return false
	}

	// A new line length starts a fresh set of seen ends.
	if s.RotatedEnds == nil || s.RotatedAt != len(s.Line) {
		s.RotatedEnds = pathcover.NewBitset(s.N)
		s.RotatedEnds.Add(s.Line[0])
		s.RotatedEnds.Add(s.Line[last])
		s.RotatedAt = len(s.Line)
	}

	bestScore, bestPivot, bestAtTail, bestNewEnd := 0, 0, false, uint32(0)
	for _, atTail := range []bool{true, false} {
		end, otherEnd := s.Line[last], s.Line[0]
		if !atTail {
			end, otherEnd = otherEnd, end
		}

		for u := range s.Adj[end].All() {
			i := int(s.Pos[u])
			if s.PieceOf[u] != pathcover.NoIndex || (atTail && i >= last-1) || (!atTail && i <= 1) {
				continue
			}
			var newEnd uint32
			if atTail {
				newEnd = s.Line[i+1]
			} else {
				newEnd = s.Line[i-1]
			}
			if s.RotatedEnds.Has(newEnd) {
				continue
			}

			score := 1
			if s.HasOffLineNeighbour(newEnd) || (len(s.Line) == s.N && s.HasEdge(newEnd, otherEnd)) {
				score = 2
			}
			if score > bestScore {
				bestScore, bestPivot, bestAtTail, bestNewEnd = score, i, atTail, newEnd
			}
		}
	}
	if bestScore == 0 {
		return false
	}

	if bestAtTail {
		s.ReverseLine(bestPivot+1, last)
	} else {
		s.ReverseLine(0, bestPivot-1)
	}
	s.RotatedEnds.Add(bestNewEnd)

	return true
}
