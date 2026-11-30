package paint

import (
	"maps"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
)

type Take struct {
	Account cpsession.AccountID
	Tile    drawings.TileID
	Flag    string
	At      time.Time
}

// Each tile, with the account whose take of it for the flag came last: the holder it must still have to be read.
type Painting struct {
	Flag  string
	Tiles map[drawings.TileID]cpsession.AccountID
}

func PaintingsOf(takes []Take, least int) []Painting {
	byFlag := map[string]map[drawings.TileID]cpsession.AccountID{}
	for _, take := range takes {
		if take.Account == cpsession.NoAccount {
			continue
		}
		tiles, ok := byFlag[take.Flag]
		if !ok {
			tiles = map[drawings.TileID]cpsession.AccountID{}
			byFlag[take.Flag] = tiles
		}
		tiles[take.Tile] = take.Account
	}

	var paintings []Painting
	for _, flag := range slices.Sorted(maps.Keys(byFlag)) {
		if len(byFlag[flag]) >= least {
			paintings = append(paintings, Painting{Flag: flag, Tiles: byFlag[flag]})
		}
	}
	return paintings
}

func (p Painting) IDs() []drawings.TileID {
	return slices.Sorted(maps.Keys(p.Tiles))
}

func (p Painting) Held(onMap map[drawings.TileID]drawings.MapTile) []drawings.Tile {
	var held []drawings.Tile
	for _, id := range p.IDs() {
		if tile, ok := onMap[id]; ok && tile.Holder == p.Tiles[id] && tile.Flag == p.Flag {
			held = append(held, tile.Tile)
		}
	}
	return held
}
