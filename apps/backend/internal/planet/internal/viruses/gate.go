// Package viruses is a virus's way from the hand to the map, and the runner that spreads it: the rules it plays by are
// clicks.Virus and clicks.Contagion, since the map keeps every live virus with its tiles.
package viruses

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type Tiles interface {
	Owner(tile uint32) (string, bool)
	Shields(tile uint32) int
	VirusAim(tile uint32, target *clicks.OccupationTarget) bool
}

type Allegiances interface {
	Played(ctx context.Context, payer clicks.Payer, asked string) (string, error)
}

type Reach interface {
	Refuses(flag string, tile uint32) error
}

type Refusals interface {
	Refusal(ctx context.Context, payer clicks.Payer) (clicks.Refusal, bool, error)
}

func NewGate(tiles Tiles, countries clicks.Flags, allegiances Allegiances, reach Reach, refusals Refusals) Gate {
	return Gate{tiles: tiles, countries: countries, allegiances: allegiances, reach: reach, refusals: refusals}
}

// Gate refuses a virus before it leaves the hand: a banned caller, a flag it does not play for, a tile out of its reach,
// and a protected or stale target. On land its own flag and shields also block a dose. The map checks the tile again under its lock.
type Gate struct {
	tiles       Tiles
	countries   clicks.Flags
	allegiances Allegiances
	reach       Reach
	refusals    Refusals
}

// A failed read of the refusals or of the flag refuses nothing, as for a click.
// Aim answers the flag the virus is for: the one the caller plays for, whatever flag the page asked.
func (g Gate) Aim(ctx context.Context, payer clicks.Payer, tile uint32, asked string, target *clicks.OccupationTarget) (string, error) {
	if refusal, refused, err := g.refusals.Refusal(ctx, payer); err == nil && refused {
		return "", refusal
	}
	country, err := g.allegiances.Played(ctx, payer, asked)
	if err != nil && !errors.Is(err, allegiances.ErrUnread) {
		return "", err //nolint:wrapcheck // the book names why.
	}
	if err := clicks.CheckFlag(ctx, g.countries, country); err != nil {
		return "", err //nolint:wrapcheck // the check names it.
	}
	owner, ok := g.tiles.Owner(tile)
	if !ok {
		return "", fmt.Errorf("%w: %d", clicks.ErrTileOutOfRange, tile)
	}
	if err := g.reach.Refuses(country, tile); err != nil {
		return "", err //nolint:wrapcheck // the reach names the tile and the flag.
	}
	// A player can infect cover over their own flag. A missing occupation
	// target must never infect the flag that the cover conceals.
	if !g.tiles.VirusAim(tile, target) || (target == nil && (owner == country || g.tiles.Shields(tile) > 0)) {
		return "", fmt.Errorf("tile %d: %w", tile, clicks.ErrNotInfectable)
	}

	return country, nil
}
