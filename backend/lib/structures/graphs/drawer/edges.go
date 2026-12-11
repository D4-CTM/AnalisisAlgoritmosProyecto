package drawer

import (
	"backend/lib/structures/bfs"
	"iter"
)

// Yields every parent/son link of `bt`, parents in BFS order (level by level).
// Created by claude.
func treeEdges(bt *bfs.BfsTree) iter.Seq2[uint32, uint32] {
	return func(yield func(uint32, uint32) bool) {
		for _, level := range bt.Levels() {
			for _, parent := range level {
				for _, son := range bt.Sons[parent] {
					if !yield(parent, son) {
						return
					}
				}
			}
		}
	}
}

// Yields every cross edge of `bt` (each undirected edge once, u < v).
// Created by claude.
func crossEdges(bt *bfs.BfsTree) iter.Seq2[uint32, uint32] {
	return func(yield func(uint32, uint32) bool) {
		for _, level := range bt.Levels() {
			for _, u := range level {
				for _, v := range bt.Cross[u] {
					if u < v {
						if !yield(u, v) {
							return
						}
					}
				}
			}
		}
	}
}
