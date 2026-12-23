package enclose_click

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
)

type Enclosures interface {
	Held(ctx context.Context, holder charges.Holder) (charges.Held, error)
}

func New(implementation click_usecase.IUseCase, enclosures Enclosures, terrain charges.Terrain, annexer Annexer,
	rules func() charges.Rules,
) *UseCase {
	return &UseCase{implementation: implementation, enclosures: enclosures, terrain: terrain, annexer: annexer, rules: rules}
}

type UseCase struct {
	implementation click_usecase.IUseCase
	enclosures     Enclosures
	terrain        charges.Terrain
	annexer        Annexer
	rules          func() charges.Rules
}

func (u *UseCase) Execute(ctx context.Context, in click_usecase.In) (click_usecase.Out, error) {
	if !in.Enclose {
		return u.implementation.Execute(ctx, in)
	}

	rules := u.rules().Enclose
	if rules.Off {
		return u.implementation.Execute(ctx, in)
	}

	payer := clicks.PayerOf(ctx)
	holder := charges.HolderOf(payer)

	armed, err := u.armed(ctx, holder, rules)
	if err != nil {
		return click_usecase.Out{}, err
	}

	out, err := u.implementation.Execute(ctx, in)
	if err != nil || !armed {
		return out, err
	}

	// Only the last hit can restore a wall, and only for the flag
	// underneath. A liberation is never itself a PvP take.
	if out.Outcome != clicks.Taken && (in.Occupation == nil || !u.terrain.Holds(in.TileID, in.CountryID)) {
		return out, nil
	}

	pocket := u.terrain.PocketClosedBy(in.TileID, in.CountryID, rules.MaxTiles)
	sprung, err := u.annexer.Annex(ctx, holder, in, pocket, rules)
	out.Sprung = append(out.Sprung, sprung...)

	return out, err
}

func (u *UseCase) armed(ctx context.Context, holder charges.Holder, rules charges.EncloseRules) (bool, error) {
	if rules.Unlimited {
		return true, nil
	}

	held, err := u.enclosures.Held(ctx, holder)
	if err != nil {
		return false, err
	}

	return held.Enclosures > 0, nil
}
