package click_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type TilesChecker interface {
	CheckTile(tile uint32) bool
}

type Tiles interface {
	Click(ctx context.Context, tile uint32, flag string) (clicks.Impact, error)
}

type In struct {
	TileID    uint32
	CountryID string

	Spread      bool
	Enclose     bool
	Occupation  *clicks.OccupationTarget
	Advance     *clicks.MapVersion
	AdvanceCost int // looked up on the server
	// Set only by the throttle for a strike or advance. Called under the map lock
	// after validating the instance, generation and exposure.
	Debit func() bool
}

type Out struct {
	// The flag the click played for, which the allegiance names and not the page.
	Country string

	Budget clicks.Budget

	Limited bool

	Outcome clicks.Outcome
	Advance *clicks.Advance
	// The flag the tile wore before the click.
	Owner string
	// The traps the click's takes sprang: its tile's, and its spread's and enclosure's.
	Sprung []clicks.TrapSnapshot
}

type IUseCase interface {
	Execute(ctx context.Context, in In) (Out, error)
}

func New(tilesChecker TilesChecker, tiles Tiles, flags clicks.Flags) *UseCase {
	return &UseCase{tilesChecker: tilesChecker, tiles: tiles, flags: flags}
}

type UseCase struct {
	tilesChecker TilesChecker
	tiles        Tiles
	flags        clicks.Flags
}

func (u *UseCase) Execute(ctx context.Context, in In) (Out, error) {
	if in.Spread && in.Enclose {
		return Out{}, clicks.ErrBonusesTogether
	}

	if err := clicks.CheckFlag(ctx, u.flags, in.CountryID); err != nil {
		return Out{}, err //nolint:wrapcheck // the check names it.
	}

	if !u.tilesChecker.CheckTile(in.TileID) {
		return Out{}, fmt.Errorf("%w: %d", clicks.ErrTileOutOfRange, in.TileID)
	}

	impact, err := u.tiles.Click(ctx, in.TileID, in.CountryID)
	if err != nil {
		return Out{}, fmt.Errorf("failed to set tile: %w", err)
	}

	return Out{Outcome: impact.Outcome, Owner: impact.Owner, Sprung: clicks.Sprung([]clicks.Impact{impact})}, nil
}
