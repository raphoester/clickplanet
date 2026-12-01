package moves

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Holdings interface {
	HeldBy(account AccountID) int
}

type Stages interface {
	Stage() clicks.Stage
}

func NewOffers(store Store, flags clicks.Flags, lock func() bool, stages Stages, holdings Holdings, clock cptime.Clock) Offers {
	return Offers{store: store, flags: flags, lock: lock, stages: stages, holdings: holdings, clock: clock}
}

// Offers says which offer an account must answer now: none while the rules lock the flags or an arena plays, nor for a
// flag that is not playable; one of an account that holds no tile then is over, with nothing to move.
type Offers struct {
	store    Store
	flags    clicks.Flags
	lock     func() bool
	stages   Stages
	holdings Holdings
	clock    cptime.Clock
}

// Pending is the offer the account must answer now and the tiles it holds: ErrNoOffer for none.
func (o Offers) Pending(ctx context.Context, account AccountID) (Offer, int, error) {
	if o.lock() || o.stages.Stage().Map != clicks.World {
		return Offer{}, 0, ErrNoOffer
	}
	offer, err := o.store.Waiting(ctx, account)
	if err != nil {
		return Offer{}, 0, err //nolint:wrapcheck // the store names it, ErrNoOffer too.
	}
	playable, err := o.flags.Playable(ctx, offer.flag)
	if err != nil {
		return Offer{}, 0, fmt.Errorf("failed to read whether %q plays: %w", offer.flag, err)
	}
	if !playable {
		return Offer{}, 0, ErrNoOffer
	}
	if held := o.holdings.HeldBy(account); held > 0 {
		return offer, held, nil
	}
	if err := o.Answer(ctx, offer, Offer.EmptyAt); err != nil {
		return Offer{}, 0, err
	}
	return Offer{}, 0, ErrNoOffer
}

// Answer keeps the offer of the flag as the answer leaves it, if it still waits.
func (o Offers) Answer(ctx context.Context, offer Offer, answer func(Offer, time.Time) (Offer, error)) error {
	return o.store.Change(ctx, offer.account, offer.flag, func(kept Offer) (Offer, error) { //nolint:wrapcheck // the store names it.
		return answer(kept, o.clock.Now())
	})
}
