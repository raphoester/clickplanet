package placements

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type Tiles interface {
	Owner(tile uint32) (string, bool)
	Shields(tile uint32) int
}

type Allegiances interface {
	Played(ctx context.Context, payer clicks.Payer, asked string) (string, error)
}

func NewGate(tiles Tiles, countries clicks.Flags, allegiances Allegiances, rules func() charges.Rules) Gate {
	return Gate{tiles: tiles, countries: countries, allegiances: allegiances, rules: rules}
}

// Gate refuses a placement before a shield leaves the hand. The map checks the tile again when the shield comes.
type Gate struct {
	tiles       Tiles
	countries   clicks.Flags
	allegiances Allegiances
	rules       func() charges.Rules
}

type Aim struct {
	Tile    uint32
	Country string
	Most    int
}

// Aim is for the flag the caller plays for, whatever flag the page asked.
func (g Gate) Aim(ctx context.Context, payer clicks.Payer, tile uint32, asked string) (Aim, error) {
	country, err := g.allegiances.Played(ctx, payer, asked)
	if err != nil && !errors.Is(err, allegiances.ErrUnread) {
		return Aim{}, err //nolint:wrapcheck // the book names why.
	}
	if err := clicks.CheckFlag(ctx, g.countries, country); err != nil {
		return Aim{}, err //nolint:wrapcheck // the check names it.
	}

	owner, ok := g.tiles.Owner(tile)
	if !ok {
		return Aim{}, fmt.Errorf("%w: %d", clicks.ErrTileOutOfRange, tile)
	}

	most := g.rules().Shield.PerTile
	if err := clicks.ShieldError(owner, country, g.tiles.Shields(tile), most); err != nil {
		return Aim{}, fmt.Errorf("tile %d: %w", tile, err)
	}

	return Aim{Tile: tile, Country: country, Most: most}, nil
}
