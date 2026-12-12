package check_expiry_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Inspector interface {
	Inspect(ctx context.Context, attempt checkouts.Attempt) (checkouts.Live, error)
}

type Store interface {
	Retire(ctx context.Context, attempt checkouts.Attempt, at time.Time) error
}

type UseCase struct {
	clock cptime.Clock
	pages Inspector
	store Store
}

func New(clock cptime.Clock, pages Inspector, store Store) *UseCase {
	return &UseCase{clock: clock, pages: pages, store: store}
}

// CheckExpiry can only retire the session the buyer's pending checkout named. A provider failure leaves
// the local answer usable. Only the webhook can establish payment or a failed bank debit.
func (u *UseCase) CheckExpiry(ctx context.Context, id orders.CheckoutID, order orders.Snapshot, session string) error {
	ref, err := checkouts.ParseSessionID(session)
	if err != nil {
		return fmt.Errorf("read the pending session: %w", err)
	}
	placed, err := orders.Resume(id, order, "")
	if err != nil {
		return fmt.Errorf("read the pending order: %w", err)
	}
	a := checkouts.Attempt{Order: placed, Session: ref}
	probe, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	page, err := u.pages.Inspect(probe, a)
	if err != nil || !page.Expired || probe.Err() != nil {
		return nil
	}
	if err := u.store.Retire(ctx, a, u.clock.Now()); err != nil {
		return fmt.Errorf("record confirmed checkout expiry: %w", err)
	}
	return nil
}
