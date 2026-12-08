package branchpruner

import (
	"slices"
	"testing"
)

// rotated matches reversing the stretch between the end and the pivot, and the line's edge hash moves by the one edge
// the rotation swaps.
func TestRotated(t *testing.T) {
	cur := []uint32{4, 7, 1, 9, 0, 3, 8}
	k := len(cur) - 1

	lineHash := func(seq []uint32) uint64 {
		h := uint64(0)
		for i := 1; i < len(seq); i++ {
			h ^= edgeHash(seq[i-1], seq[i])
		}
		return h
	}

	for _, end := range []int{0, k} {
		for i := 2; i < k-1; i++ {
			want := slices.Clone(cur)
			cut := cur[i+1]
			if end == k {
				slices.Reverse(want[i+1:])
			} else {
				slices.Reverse(want[:i])
				cut = cur[i-1]
			}

			got := make([]uint32, len(cur))
			rotated(got, cur, end, i)
			if !slices.Equal(got, want) {
				t.Errorf("end %d, pivot %d: got %v, want %v", end, i, got, want)
			}

			a := cur[i]
			if h := lineHash(cur) ^ edgeHash(cut, a) ^ edgeHash(cur[end], a); h != lineHash(want) {
				t.Errorf("end %d, pivot %d: incremental hash differs from the rotated line's", end, i)
			}
		}
	}
}
