package postgres_rules_store

import (
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// Loot is how the rules row's loot reads: its columns, and where each lands.
type Loot struct {
	// The columns, in order, with the intervals in seconds.
	Select               string
	boxEvery, virusEvery float64
}

func LootColumns() *Loot {
	return &Loot{
		Select: `extract(epoch FROM box_every), boxes_max, box_front_share, box_spread, box_enclose, box_virus, box_bomb,
		       spread_held, spread_per_box, spread_rings, enclose_held, enclose_per_box, enclose_max_tiles, virus_held,
		       extract(epoch FROM virus_every), virus_infections, bombs_held, bomb_range, bomb_rings, box_shield,
		       shield_held, shield_per_box, shield_per_tile, box_refill, refill_held`,
	}
}

// Into is where a scan of Select puts each column.
func (l *Loot) Into(loot *rules.Loot) []any {
	return []any{
		&l.boxEvery, &loot.BoxesMax, &loot.FrontShare, &loot.Weights.Spread, &loot.Weights.Enclose,
		&loot.Weights.Virus, &loot.Weights.Bomb, &loot.SpreadHeld, &loot.SpreadPerBox, &loot.SpreadRings,
		&loot.EncloseHeld, &loot.EnclosePerBox, &loot.EncloseMaxTiles, &loot.VirusHeld, &l.virusEvery,
		&loot.VirusInfections, &loot.BombsHeld, &loot.BombRange, &loot.BombRings, &loot.Weights.Shield,
		&loot.ShieldHeld, &loot.ShieldPerBox, &loot.ShieldPerTile, &loot.Weights.Refill, &loot.RefillHeld,
	}
}

// Done sets the intervals the scan read.
func (l *Loot) Done(loot *rules.Loot) {
	loot.BoxEvery = time.Duration(l.boxEvery * float64(time.Second))
	loot.VirusEvery = time.Duration(l.virusEvery * float64(time.Second))
}
