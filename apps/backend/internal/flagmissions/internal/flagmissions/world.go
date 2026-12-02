package flagmissions

import (
	"cmp"
	"context"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
)

type Holding struct {
	Country string
	Tiles   uint32
}

type Territory struct {
	Flag    string
	Tiles   uint32
	Grounds []Holding
	Shields uint32
}

// World is the map a flag's mission is drawn on, and its board's scale: a floor of tiles is as much ground on any board.
type World struct {
	Territories  []Territory
	CountrySizes []Holding
	Scale        cpboards.Scale
}

// The floors, in earth-1's tiles: each is as much ground on the world's board (World.atLeast).
const (
	rivalAtLeast  = 1_000
	groundAtLeast = 3_000
	openAtLeast   = 1_000
)

func (w World) atLeast(tiles uint32) uint32 {
	return uint32(w.Scale.Tiles(int(tiles))) //nolint:gosec // a floor of a few thousand tiles.
}

// The flags holding rivalAtLeast tiles but the flag, the biggest first.
func (w World) RivalsOf(flag string) []Holding {
	var rivals []Holding
	for _, held := range w.Territories {
		if held.Flag != flag && held.Tiles >= w.atLeast(rivalAtLeast) {
			rivals = append(rivals, Holding{Country: held.Flag, Tiles: held.Tiles})
		}
	}
	slices.SortFunc(rivals, func(a, b Holding) int {
		return cmp.Or(cmp.Compare(b.Tiles, a.Tiles), cmp.Compare(a.Country, b.Country))
	})
	return rivals
}

// The shields standing on the flag's tiles.
func (w World) ShieldsOf(flag string) uint32 {
	for _, held := range w.Territories {
		if held.Flag == flag {
			return held.Shields
		}
	}
	return 0
}

// A country's land, and how many of its tiles a flag does not hold.
type Ground struct {
	Country string
	Open    uint32
}

// The countries of groundAtLeast tiles or more but the flag, with openAtLeast tiles the flag does not hold, by code.
func (w World) GroundsOf(flag string) []Ground {
	held := make(map[string]uint32)
	for _, territory := range w.Territories {
		if territory.Flag != flag {
			continue
		}
		for _, ground := range territory.Grounds {
			held[ground.Country] = ground.Tiles
		}
	}

	var grounds []Ground
	for _, size := range w.CountrySizes {
		if size.Country != flag && size.Tiles >= w.atLeast(groundAtLeast) && size.Tiles >= held[size.Country]+w.atLeast(openAtLeast) {
			grounds = append(grounds, Ground{Country: size.Country, Open: size.Tiles - held[size.Country]})
		}
	}
	slices.SortFunc(grounds, func(a, b Ground) int { return cmp.Compare(a.Country, b.Country) })
	return grounds
}

type Planet interface {
	World(ctx context.Context) (World, error)
}

type Allegiances interface {
	FlagOf(ctx context.Context, account AccountID) (string, error)
}
