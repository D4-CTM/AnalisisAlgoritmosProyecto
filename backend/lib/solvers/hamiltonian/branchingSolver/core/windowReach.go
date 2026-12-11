package core

import (
	"backend/lib/solvers/hamiltonian/branchingSolver/utilities"
	pathcover "backend/lib/solvers/hamiltonian/pathCover/core"
)

// windowReach runs once every plain window has failed. It gives each piece a window of MaxHeldKarpWindow vertices that
// also takes in pieces reachable only through other pieces of the window, so a piece that touches no line vertex near
// the stretch can still get in. A piece whose window gains nothing over the plain one is skipped.
func windowReach(s *pathcover.State) bool {
	for p := range s.Pieces {
		if s.Stopped() {
			return false
		}
		if placePiece(s, p, utilities.MaxHeldKarpWindow, true) {
			return true
		}
	}

	return false
}
