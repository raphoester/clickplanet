package hear_renewal_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

type In struct {
	Event notices.EventID
	Told  renewals.Told
}

type Gateway interface {
	Cancel(ctx context.Context, id renewals.SubscriptionID) error
}

func New(db cpatomic.Transactioner, inbox notices.Inbox, store renewals.Store, removals checkouts.Removals, gateway Gateway) *UseCase {
	return &UseCase{db: db, inbox: inbox, store: store, removals: removals, gateway: gateway}
}

type UseCase struct {
	db       cpatomic.Transactioner
	inbox    notices.Inbox
	store    renewals.Store
	removals checkouts.Removals
	gateway  Gateway
}

// Execute keeps what Stripe told last of a subscription: begun, stopped by its buyer here or on Link, or ended.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		fresh, err := u.inbox.Keep(ctx, in.Event, in.Told.At)
		if err != nil || !fresh {
			return err //nolint:wrapcheck // the inbox named it.
		}
		kept, err := u.store.Renewal(ctx, in.Told.ID)
		found := !errors.Is(err, renewals.ErrUnknownRenewal)
		if err != nil && found {
			return fmt.Errorf("failed to read the renewal: %w", err)
		}
		heard, changed, err := renewals.Heard(kept, found, in.Told)
		if err != nil || !changed {
			return err //nolint:wrapcheck // the renewal named it.
		}
		if err := u.store.Save(ctx, heard); err != nil {
			return fmt.Errorf("failed to keep the renewal: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to hear the subscription %s: %w", in.Told.ID, err)
	}
	if in.Told.State != renewals.Ended {
		removed, err := u.removals.Removed(ctx, in.Told.Order)
		if err != nil {
			return fmt.Errorf("check flag after renewal: %w", err)
		}
		if removed {
			if err := u.gateway.Cancel(ctx, in.Told.ID); err != nil {
				return fmt.Errorf("cancel late subscription: %w", err)
			}
		}
	}
	return nil
}
