//go:build testing

package charges

import "time"

// TestRules mirrors the default charge rules seeded by migrations.
func TestRules() Rules {
	return Rules{
		Refill:  RefillRules{Storage: StorageRules{10000, 10000, 10000}, Held: 1},
		Spread:  SpreadRules{Clicks: 16, Rings: 1, Storage: StorageRules{1250, 2500, 3750}},
		Bomb:    BombRules{Storage: StorageRules{10000, 10000, 10000}, Rings: 4, Held: 1, Tsunami: TsunamiRules{Rings: 16, Depth: 4, Bombs: 2, Off: true}},
		Enclose: EncloseRules{Storage: StorageRules{3334, 6667, 10000}, MaxTiles: 25, Held: 3},
		Shield:  ShieldRules{Held: 30, PerTile: 10, Storage: StorageRules{500, 1000, 1500}},
		Virus:   VirusRules{Storage: StorageRules{10000, 10000, 10000}, Infections: 32, Every: 20 * time.Second, Held: 1},
		Mine:    MineRules{Storage: StorageRules{3334, 6667, 10000}, Held: 3, Rings: 2},
		Trap:    TrapRules{Storage: StorageRules{3334, 6667, 10000}, Held: 3, Clicks: 10},
		Rally:   RallyRules{Storage: StorageRules{3334, 6667, 10000}, Held: 3, Rings: 18, Lasts: 3 * time.Minute, Cost: 0.5},
	}
}
