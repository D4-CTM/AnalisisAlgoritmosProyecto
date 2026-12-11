package share

import (
	"iter"
	"math/bits"
)

// Bitset is a set of vertices, one bit per vertex.
type Bitset []uint64

// NewBitset returns an empty set that can hold the vertices 0 to n-1.
func NewBitset(n int) Bitset {
	return make(Bitset, (n+63)/64)
}

// Has reports whether v is in the set.
func (b Bitset) Has(v uint32) bool {
	return b[v/64]&(1<<(v%64)) != 0
}

// Add puts v in the set.
func (b Bitset) Add(v uint32) {
	b[v/64] |= 1 << (v % 64)
}

// Remove takes v out of the set.
func (b Bitset) Remove(v uint32) {
	b[v/64] &^= 1 << (v % 64)
}

// Count returns how many vertices the set holds.
func (b Bitset) Count() int {
	total := 0
	for _, word := range b {
		total += bits.OnesCount64(word)
	}

	return total
}

// All yields the vertices of the set in increasing order.
func (b Bitset) All() iter.Seq[uint32] {
	return func(yield func(uint32) bool) {
		for w, word := range b {
			for word != 0 {
				v := uint32(w*64 + bits.TrailingZeros64(word))
				if !yield(v) {
					return
				}
				word &= word - 1
			}
		}
	}
}
