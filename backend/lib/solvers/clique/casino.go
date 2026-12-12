package clique

import "backend/lib/structures/graphs/graph"

// CasinoPlayer describes a VIP gambler node in the casino collusion detection scenario.
type CasinoPlayer struct {
	ID   uint32 `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// CasinoScenario returns a deterministic 18-player Casino VIP collusion graph (`k = 5`),
// player metadata, and its edge list.
//
// The scenario models shared betting/signaling links:
//   - Players {2, 5, 8, 11, 14} form a hidden 5-player collusion syndicate (K_5).
//   - Players {0, 1, 3, 4} and {6, 7, 9, 10} form 4-player decoy groups (K_4) with cross-links.
//   - Remaining players have sparse connections pruned in Phase 1 (k-core).
func CasinoScenario() (*graph.BitMapGraph, []CasinoPlayer, [][2]uint32) {
	players := []CasinoPlayer{
		{0, "Ace", "High Roller"},
		{1, "Vega", "Blackjack VIP"},
		{2, "BluffBella", "Poker Pro"},
		{3, "ChipCharlie", "Roulette VIP"},
		{4, "DealerDan", "Baccarat VIP"},
		{5, "RoyalRex", "Poker Pro"},
		{6, "JackpotJade", "Craps VIP"},
		{7, "KickerKen", "Blackjack VIP"},
		{8, "MartingaleMia", "Poker Pro"},
		{9, "NoirNate", "Roulette VIP"},
		{10, "OddsOscar", "Sportsbook VIP"},
		{11, "QueenQuinn", "Poker Pro"},
		{12, "LuckyLeo", "Slots VIP"},
		{13, "TurboTess", "Roulette VIP"},
		{14, "StackSam", "Poker Pro"},
		{15, "PitBossPaul", "Floor Guest"},
		{16, "DiamondDana", "Baccarat VIP"},
		{17, "FlushFrank", "Slots VIP"},
	}

	edges := [][2]uint32{
		// Hidden 5-player collusion syndicate: {2, 5, 8, 11, 14}
		{2, 5}, {2, 8}, {2, 11}, {2, 14},
		{5, 8}, {5, 11}, {5, 14},
		{8, 11}, {8, 14},
		{11, 14},

		// Decoy group A: {0, 1, 3, 4} (K_4) plus extra links to look suspicious
		{0, 1}, {0, 3}, {0, 4},
		{1, 3}, {1, 4},
		{3, 4},
		{0, 2}, {1, 2}, {3, 5}, {4, 8},

		// Decoy group B: {6, 7, 9, 10} (K_4) with cross-links
		{6, 7}, {6, 9}, {6, 10},
		{7, 9}, {7, 10},
		{9, 10},
		{6, 11}, {7, 14}, {9, 5}, {10, 2},

		// Innocent / sparse VIP players (pruned by 4-core)
		{12, 0}, {12, 1}, {13, 3}, {13, 6},
		{15, 16}, {16, 17}, {15, 17},
		{17, 12},
	}

	g, err := graph.NewEmpty(uint32(len(players)), graph.BIT_MAP)
	if err != nil {
		panic(err)
	}
	for _, e := range edges {
		g.AddEdge(e[0], e[1], 1)
	}

	return g.(*graph.BitMapGraph), players, edges
}
