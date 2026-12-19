package enclose_click

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
)

type Encloser interface {
	// Enclose answers the traps its takes sprang, the ones before a failure too.
	Enclose(ctx context.Context, enclosure clicks.Enclosure, inside []uint32) ([]clicks.TrapSnapshot, error)
}

type Spender interface {
	Spend(ctx context.Context, holder charges.Holder, kind charges.Kind) error
}

type Annexer struct {
	encloser Encloser
	spender  Spender
}

func NewAnnexer(encloser Encloser, spender Spender) Annexer {
	return Annexer{encloser: encloser, spender: spender}
}

// Annex answers the traps the pocket's takes sprang.
func (a Annexer) Annex(ctx context.Context, holder charges.Holder, closing click_usecase.In, pocket charges.Pocket,
	rules charges.EncloseRules,
) ([]clicks.TrapSnapshot, error) {
	if pocket.Empty() {
		return nil, nil
	}
	if !rules.Unlimited {
		if err := a.spender.Spend(ctx, holder, charges.KindEncloseClicks); err != nil {
			if errors.Is(err, charges.ErrNotHeld) || errors.Is(err, charges.ErrOff) {
				return nil, nil
			}
			return nil, err
		}
	}

	sprung, err := a.encloser.Enclose(ctx, pocket.Enclosure(closing.CountryID, closing.TileID), pocket.Inside())
	if err != nil {
		return sprung, fmt.Errorf("failed to take the pocket closed at tile %d: %w", closing.TileID, err)
	}

	return sprung, nil
}
