package pay_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// Grants keeps each grant paid and what it kept, in the payment's transaction where it can.
type Grants interface {
	// Record answers whether this call recorded the grant, or what the grant kept when it was recorded before.
	Record(ctx context.Context, grant charges.GrantID, at time.Time) (first bool, kept int, err error)
	Settle(ctx context.Context, grant charges.GrantID, kept int) error
}

type Charger interface {
	Grant(ctx context.Context, holder charges.Holder, kind charges.Kind, amount int) (charges.Gain, error)
	Held(ctx context.Context, holder charges.Holder) (charges.Held, error)
}

// Streams tell the account's own streams what a grant added, so the page shows a reward the answer did not carry.
type Streams interface {
	PublishGranted(holder charges.Holder, gain charges.Gain)
}

type In struct {
	Grant  charges.GrantID
	Holder charges.Holder
	Kind   charges.Kind
	Amount int
}

// Out is how many of the kind the hand kept, fewer than granted when its stack is full, and the hand after.
type Out struct {
	Kept int
	Held charges.Held
}

func New(
	transactioner cpatomic.Transactioner, grants Grants, charger Charger, streams Streams, clock cptime.Clock,
) *UseCase {
	return &UseCase{transactioner: transactioner, grants: grants, charger: charger, streams: streams, clock: clock}
}

// UseCase pays a grant another module makes at once (InternalService/GrantCharges). It is the GrantCharges command's
// path (apply_grant_usecase) with an answer, since the player is told what it kept.
type UseCase struct {
	transactioner cpatomic.Transactioner
	grants        Grants
	charger       Charger
	streams       Streams
	clock         cptime.Clock
}

// Execute grants once per grant: told again, it keeps nothing more and answers what the grant kept and the hand as it is.
func (u *UseCase) Execute(ctx context.Context, in In) (Out, error) {
	var (
		out     Out
		granted *charges.Gain
	)
	if err := u.transactioner.InTx(ctx, func(ctx context.Context) error {
		first, kept, err := u.grants.Record(ctx, in.Grant, u.clock.Now())
		if err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		if !first {
			held, err := u.charger.Held(ctx, in.Holder)
			out = Out{Kept: kept, Held: held}
			return err
		}
		gain, err := u.charger.Grant(ctx, in.Holder, in.Kind, in.Amount)
		if err != nil {
			return err //nolint:wrapcheck // the charger named it.
		}
		out, granted = Out{Kept: gain.Count(in.Kind), Held: gain.After}, &gain
		return u.grants.Settle(ctx, in.Grant, out.Kept) //nolint:wrapcheck // the store named it.
	}); err != nil {
		return Out{}, err
	}

	// After the commit, so a stream never shows what a rollback took back.
	if granted != nil {
		u.streams.PublishGranted(in.Holder, *granted)
	}
	return out, nil
}
