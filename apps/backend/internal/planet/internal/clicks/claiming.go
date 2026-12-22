package clicks

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type Impact struct {
	Tile    uint32
	Owner   string
	Outcome Outcome
	Shields int
	// Set when this take made the tile's province whole and fortified it.
	Fortified *Fortification
	// Set when this take felled a flag's capital in an arena.
	KnockedOut *KnockOut
	// Set on the last take of a write from a flag when the write cut land of that flag from its capital.
	CutOff *CutOff
	// Set when this take sprang a trap: the take's player loses the trap's clicks.
	Sprung *TrapSnapshot
}

// The tiles under the lock of one claim: nothing else reads or writes them until it ends.
type Claimable interface {
	Tile(id uint32) (Tile, error)
	Set(ctx context.Context, tile Tile) error
	Click(ctx context.Context, tile Tile) error
	Fortify(ctx context.Context, tile uint32, flag string, most int) (Fortification, error)
	KnockOut(ctx context.Context, tile uint32, flag string) (KnockOut, error)
	// CutOff clears the land of the flag its losses cut from its capital.
	CutOff(losses Losses) (CutOff, error)
	// Trip sets off the tile's mine and springs its trap, of the ones it holds: a take by another flag is landing on it.
	// A trap sprung leaves the map, and is answered.
	Trip(tile uint32) (Trap, bool)
}

type ClaimableTiles interface {
	Claim(ctx context.Context, write func(tiles Claimable) error) error
	Enclose(ctx context.Context, enclosure Enclosure, write func(tiles Claimable) error) error
}

func NewClaiming(tiles ClaimableTiles, shieldsPerTile func() int, snare Snare) Claiming {
	return Claiming{tiles: tiles, shieldsPerTile: shieldsPerTile, snare: snare}
}

type Claiming struct {
	tiles          ClaimableTiles
	shieldsPerTile func() int
	snare          Snare
}

func (c Claiming) Click(ctx context.Context, tile uint32, flag string) (Impact, error) {
	return c.claimOne(ctx, tile, flag, clicking)
}

func (c Claiming) Claim(ctx context.Context, tile uint32, flag string) (Impact, error) {
	return c.claimOne(ctx, tile, flag, setting)
}

// Enclose claims the tiles inside as one write, which every stream hears as one change. A capital it takes knocks its flag
// out once the whole pocket is written, so the blank leaves the pocket's takes as they are; the land it cuts off goes
// after.
func (c Claiming) Enclose(ctx context.Context, enclosure Enclosure, inside []uint32) ([]Impact, error) {
	enclosure.By = PayerOf(ctx)
	by := taker{payer: enclosure.By, snare: c.snare}
	most := c.shieldsPerTile()
	impacts := make([]Impact, 0, len(inside))
	err := c.tiles.Enclose(ctx, enclosure, func(tiles Claimable) error {
		for _, tile := range inside {
			impact, err := claim(ctx, tiles, tile, enclosure.Country, setting, most, by)
			if err != nil {
				return err
			}
			impacts = append(impacts, impact)
		}
		for i := range impacts {
			knocked, err := knockedOut(ctx, tiles, enclosure.Country, impacts[i])
			if err != nil {
				return err
			}
			impacts[i] = knocked
		}

		return cutOffAll(tiles, takesOf(enclosure.Country, impacts))
	})

	return impacts, err //nolint:wrapcheck // a pure delegation: the storage already named what failed.
}

func (c Claiming) claimOne(ctx context.Context, tile uint32, flag string, write writing) (Impact, error) {
	most := c.shieldsPerTile()
	by := taker{payer: PayerOf(ctx), snare: c.snare}
	var impact Impact
	err := c.tiles.Claim(ctx, func(tiles Claimable) error {
		taken, err := claim(ctx, tiles, tile, flag, write, most, by)
		if err != nil {
			return err
		}
		impact, err = knockedOut(ctx, tiles, flag, taken)
		if err != nil {
			return err
		}
		impacts := []Impact{impact}
		err = cutOffAll(tiles, takesOf(flag, impacts))
		impact = impacts[0]
		return err
	})

	return impact, err //nolint:wrapcheck // a pure delegation: the storage already named what failed.
}

type writing struct {
	decide func(tile Tile, flag string, by cpsession.AccountID) (Tile, Impact, error)
	put    func(tiles Claimable, ctx context.Context, tile Tile) error
}

var (
	clicking = writing{decide: Tile.Clicked, put: Claimable.Click}
	setting  = writing{decide: Tile.claimedWithoutRefusal, put: Claimable.Set}
)

func (t Tile) claimedWithoutRefusal(flag string, by cpsession.AccountID) (Tile, Impact, error) {
	claimed, impact := t.Claimed(flag, by)
	return claimed, impact, nil
}

func claim(ctx context.Context, tiles Claimable, id uint32, flag string, write writing, most int, by taker) (Impact, error) {
	tile, err := tiles.Tile(id)
	if err != nil {
		return Impact{}, err //nolint:wrapcheck // a pure delegation: the storage already named what failed.
	}

	claimed, impact, err := write.decide(tile, flag, AccountOf(ctx))
	if err != nil {
		return Impact{}, err
	}
	if impact.Outcome == Taken {
		impact = by.tripped(tiles, impact)
	}
	if err := write.put(tiles, ctx, claimed); err != nil {
		return Impact{}, err //nolint:wrapcheck // a pure delegation: the storage already named what failed.
	}
	if impact.Outcome != Taken {
		return impact, nil
	}

	return fortifiedAfter(ctx, tiles, impact, flag, most)
}

// fortifiedAfter is a take with the fortify it earned, when it made its province whole.
func fortifiedAfter(ctx context.Context, tiles Claimable, impact Impact, flag string, most int) (Impact, error) {
	fortification, err := tiles.Fortify(ctx, impact.Tile, flag, most)
	switch {
	case err == nil:
		return impact.fortified(fortification), nil
	case errors.Is(err, ErrNotWhole), errors.Is(err, ErrFortifiedAlready):
		return impact, nil
	default:
		return Impact{}, err //nolint:wrapcheck // a pure delegation: the storage already named what failed.
	}
}

func knockedOut(ctx context.Context, tiles Claimable, flag string, impact Impact) (Impact, error) {
	if impact.Outcome != Taken {
		return impact, nil
	}

	knockOut, err := tiles.KnockOut(ctx, impact.Tile, flag)
	switch {
	case err == nil:
		impact.KnockedOut = &knockOut
		return impact, nil
	case errors.Is(err, ErrNoKnockOut):
		return impact, nil
	default:
		return Impact{}, err //nolint:wrapcheck // a pure delegation: the storage already named what failed.
	}
}

func (i Impact) fortified(fortification Fortification) Impact {
	i.Fortified = &fortification
	for _, raised := range fortification.Raised {
		if raised.Tile == i.Tile {
			i.Shields = raised.Shields
		}
	}

	return i
}
