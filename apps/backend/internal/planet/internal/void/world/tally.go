package world

import (
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

var ErrTally = errors.New("occupation and holdings are from different map states")

type counts map[string]uint32

// Held returns a complete, independent tally for GetTerritories. A covered
// tile is absent from both held and gain. Restoring it changes neither the
// transfer ledger nor the player who holds it. Shielded tiles are protected.
func (f *Front) Held(raw clicks.Tally) (clicks.Tally, error) {
	var visible clicks.Tally
	flags := counts{}
	lands := make(map[clicks.LandmassID]counts)
	provinces := make(map[clicks.ProvinceID]counts)
	if f.Active() {
		for id := range f.invasion.Cells {
			tile := f.board.Read(id)
			if tile.ID != id || tile.Shields != 0 || tile.Lock != clicks.NoLock {
				return clicks.Tally{}, ErrTally
			}
			if tile.Owner == "" {
				continue
			}
			flags[tile.Owner]++
			if l := f.board.Ground.Borders().LandmassOf(id); l != clicks.NoLandmass {
				if lands[l] == nil {
					lands[l] = counts{}
				}
				lands[l][tile.Owner]++
			}
			if p := f.board.Ground.Provinces().ProvinceOf(id); p != clicks.NoProvince {
				if provinces[p] == nil {
					provinces[p] = counts{}
				}
				provinces[p][tile.Owner]++
			}
		}
	}
	countries, ok := remaining(raw.Countries, flags)
	if !ok {
		return clicks.Tally{}, ErrTally
	}
	visible.Countries = countries
	for _, row := range raw.Landmasses {
		held, ok := remaining(row.Flags, lands[row.Landmass])
		if !ok {
			return clicks.Tally{}, ErrTally
		}
		delete(lands, row.Landmass)
		if len(held) > 0 {
			row.Flags = held
			visible.Landmasses = append(visible.Landmasses, row)
		}
	}
	for _, row := range raw.Provinces {
		held, ok := remaining(row.Flags, provinces[row.Province])
		if !ok {
			return clicks.Tally{}, ErrTally
		}
		delete(provinces, row.Province)
		if len(held) > 0 {
			row.Flags = held
			visible.Provinces = append(visible.Provinces, row)
		}
	}
	if len(lands)+len(provinces) != 0 {
		return clicks.Tally{}, ErrTally
	}
	return visible, nil
}

// A stale total must never wrap around into billions of tiles.
func remaining(before []clicks.FlagTiles, losses counts) ([]clicks.FlagTiles, bool) {
	var after []clicks.FlagTiles
	for _, value := range before {
		n := losses[value.Flag]
		if n > value.Tiles {
			return nil, false
		}
		delete(losses, value.Flag)
		value.Tiles -= n
		if value.Tiles > 0 {
			after = append(after, value)
		}
	}
	return after, len(losses) == 0
}
