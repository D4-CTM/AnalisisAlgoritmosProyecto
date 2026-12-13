package clique

import (
	"backend/lib/structures/graphs/graph"
	"fmt"
)

// CasinoPlayer describes a VIP gambler node in the casino collusion detection scenario.
type CasinoPlayer struct {
	ID   uint32 `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// CasinoScenarioSpec holds the complete graph, metadata, and target clique size for a Casino VIP scenario.
type CasinoScenarioSpec struct {
	Key         string             `json:"key"`
	Title       string             `json:"title"`
	Subtitle    string             `json:"subtitle"`
	Description string             `json:"description"`
	K           uint32             `json:"k"`
	Graph       *graph.BitMapGraph `json:"-"`
	Players     []CasinoPlayer     `json:"players"`
	Edges       [][2]uint32        `json:"edges"`
}

type scenarioBuilder func() CasinoScenarioSpec

var casinoScenarios = map[string]scenarioBuilder{
	"vip":   vipCasinoScenario,
	"trap":  trapCasinoScenario,
	"clean": cleanCasinoScenario,
}

// GetCasinoScenario returns the Casino VIP scenario identified by `key` ("vip", "trap", or "clean").
// An empty key defaults to "vip".
func GetCasinoScenario(key string) (CasinoScenarioSpec, error) {
	if key == "" {
		key = "vip"
	}
	builder, ok := casinoScenarios[key]
	if !ok {
		return CasinoScenarioSpec{}, fmt.Errorf("Invalid casino scenario %q. Expected: vip, trap or clean", key)
	}
	return builder(), nil
}

func buildCasinoBitMap(verts uint32, edges [][2]uint32) *graph.BitMapGraph {
	g, err := graph.NewEmpty(verts, graph.BIT_MAP)
	if err != nil {
		panic(err)
	}
	for _, e := range edges {
		g.AddEdge(e[0], e[1], 1)
	}
	return g.(*graph.BitMapGraph)
}

func vipCasinoScenario() CasinoScenarioSpec {
	g, players, edges := CasinoScenario()
	return CasinoScenarioSpec{
		Key:         "vip",
		Title:       "VIP High-Roller Syndicate",
		Subtitle:    "18 players, target syndicate k = 5",
		Description: "A 5-player poker collusion ring hides beside two 4-player decoy tables while sparse VIP lounge guests are eliminated in the 4-core filter.",
		K:           5,
		Graph:       g,
		Players:     players,
		Edges:       edges,
	}
}

func trapCasinoScenario() CasinoScenarioSpec {
	players := []CasinoPlayer{
		{0, "ViperVera", "Poker Pro"},
		{1, "SilentSal", "Poker Pro"},
		{2, "SharkSonia", "Poker Pro"},
		{3, "CardCarl", "Poker Pro"},
		{4, "BrokerBram", "Decoy Host"},
		{5, "MirageMara", "Decoy Host"},
		{6, "ChipCora", "Roulette VIP"},
		{7, "DiceDevon", "Craps VIP"},
		{8, "FeltFelix", "Baccarat VIP"},
		{9, "GoldGina", "Blackjack VIP"},
		{10, "HouseHugo", "Sportsbook VIP"},
		{11, "IvoryIris", "Roulette VIP"},
		{12, "JokerJules", "Baccarat VIP"},
		{13, "KenoKira", "Craps VIP"},
		{14, "LoungeLiam", "Slots VIP"},
		{15, "MintMona", "Floor Guest"},
	}

	edges := [][2]uint32{
		// Hidden 4-player syndicate: {0, 1, 2, 3}
		{0, 1}, {0, 2}, {0, 3},
		{1, 2}, {1, 3},
		{2, 3},

		// High-degree decoy brokers 4 and 5 linked to syndicate pairs
		{4, 0}, {4, 1}, {4, 5},
		{5, 2}, {5, 3},

		// Support trap triangles forcing greedy construction to stall at size 3 on every seed
		{0, 6}, {4, 6}, {0, 7}, {4, 7},
		{1, 8}, {4, 8}, {1, 9}, {4, 9},
		{2, 10}, {5, 10}, {2, 11}, {5, 11},
		{3, 12}, {5, 12}, {3, 13}, {5, 13},

		// Core-preserving bridges (keep helpers at degree 3 without forming any decoy K_4)
		{6, 10}, {7, 11}, {8, 12}, {9, 13},

		// Sparse guests pruned in Phase 1a (3-core)
		{14, 6}, {15, 10}, {14, 15},
	}

	return CasinoScenarioSpec{
		Key:         "trap",
		Title:       "Decoy Broker Trap (Phase 3 Repair)",
		Subtitle:    "16 players, target syndicate k = 4",
		Description: "Two high-degree decoy brokers lure Phase 2 greedy into a dead-end triangle from every seed, forcing Phase 3 1-swap repair with tabu memory to evict the decoy and uncover the 4-player syndicate.",
		K:           4,
		Graph:       buildCasinoBitMap(uint32(len(players)), edges),
		Players:     players,
		Edges:       edges,
	}
}

func cleanCasinoScenario() CasinoScenarioSpec {
	players := []CasinoPlayer{
		{0, "AmberAlec", "Red Table VIP"},
		{1, "BerylBess", "Red Table VIP"},
		{2, "CoralCruz", "Red Table VIP"},
		{3, "DuskDrew", "Red Table VIP"},
		{4, "EmberElle", "Red Table VIP"},
		{5, "FrostFinn", "Blue Table VIP"},
		{6, "GaleGwen", "Blue Table VIP"},
		{7, "HazeHank", "Blue Table VIP"},
		{8, "IndigoInes", "Blue Table VIP"},
		{9, "JadeJude", "Blue Table VIP"},
	}

	edges := make([][2]uint32, 0, 25)
	for a := uint32(0); a < 5; a++ {
		for b := uint32(5); b < 10; b++ {
			edges = append(edges, [2]uint32{a, b})
		}
	}

	return CasinoScenarioSpec{
		Key:         "clean",
		Title:       "Clean Bipartite Room (Coloring Proof)",
		Subtitle:    "10 players (K_5,5), target syndicate k = 3",
		Description: "Every player has 5 cross-table links so all 10 survive the 2-core filter, but Phase 1b bit-parallel coloring partitions the room into 2 independent tables (< 3), certifying 100% mathematically that no 3-player syndicate exists.",
		K:           3,
		Graph:       buildCasinoBitMap(uint32(len(players)), edges),
		Players:     players,
		Edges:       edges,
	}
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
