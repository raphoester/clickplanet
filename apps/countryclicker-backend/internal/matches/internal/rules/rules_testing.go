//go:build testing

package rules

import "time"

// TheLoot is the migration's loot, for the tests.
func TheLoot() Loot {
	return Loot{
		BoxEvery: 5 * time.Second, BoxesMax: 8, FrontShare: 0.75,
		Weights:    Weights{Spread: 3, Enclose: 2, Virus: 1, Bomb: 1, Shield: 3, Refill: 2},
		SpreadHeld: 8, SpreadPerBox: 4, SpreadRings: 1,
		EncloseHeld: 3, EnclosePerBox: 3, EncloseMaxTiles: 30,
		VirusHeld: 1, VirusEvery: 10 * time.Second, VirusInfections: 32,
		BombsHeld: 1, BombRange: 5, BombRings: 2,
		ShieldHeld: 15, ShieldPerBox: 5, ShieldPerTile: 5,
		RefillHeld: 1,
	}
}
