package rallies

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Allegiances interface {
	Played(ctx context.Context, payer clicks.Payer, asked string) (string, error)
}

type Refusals interface {
	Refusal(ctx context.Context, payer clicks.Payer) (clicks.Refusal, bool, error)
}

type Calls interface {
	Last(ctx context.Context, account cpsession.AccountID) (Rally, error)
}

func NewGate(countries clicks.Flags, allegiances Allegiances, refusals Refusals, calls Calls, clock cptime.Clock) Gate {
	return Gate{countries: countries, allegiances: allegiances, refusals: refusals, calls: calls, clock: clock}
}

// Gate refuses a rally before it leaves the hand: a banned caller, a flag it does not play for, and a rally of the caller
// still on. Any point of the globe takes one, land or sea, whoever holds the tiles around it. The call checks the last
// again under its lock.
type Gate struct {
	countries   clicks.Flags
	allegiances Allegiances
	refusals    Refusals
	calls       Calls
	clock       cptime.Clock
}

// A failed read of the refusals, of the flag or of the last rally refuses nothing, as for a click.
// Call answers the flag the rally is for: the one the caller plays for, whatever flag the page asked.
func (g Gate) Call(ctx context.Context, payer clicks.Payer, account cpsession.AccountID, asked string) (string, error) {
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
	if last, err := g.calls.Last(ctx, account); err == nil && last.On(g.clock.Now()) {
		return "", ErrRallyOn
	}

	return country, nil
}
