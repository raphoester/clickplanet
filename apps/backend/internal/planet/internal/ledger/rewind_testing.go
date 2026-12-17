//go:build testing

package ledger

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

func (r *Rewind) Frames(now clicks.DenseBatch) []Frame {
	owners := make(map[uint32]Owner, len(now.Tiles)/2)
	for tile, country := range r.Opening(now) {
		if country != "" {
			owners[tile] = Owner{Country: country}
		}
	}
	return slices.AppendSeq([]Frame{{At: r.at[0], Owners: owners, Whole: true}}, r.Changes())
}

// InEra is hits of one board, all in one era of the window.
func InEra(era int, hits map[uint32]uint32) map[EraTile]uint32 {
	kept := make(map[EraTile]uint32, len(hits))
	for tile, count := range hits {
		kept[EraTile{Era: era, Tile: tile}] = count
	}
	return kept
}
