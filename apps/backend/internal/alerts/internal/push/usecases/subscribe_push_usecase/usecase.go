package subscribe_push_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	SubscriptionOf(ctx context.Context, endpoint push.Endpoint) (push.Subscription, error)
	SubscriptionsOf(ctx context.Context, account push.AccountID) (push.Subscriptions, error)
	SaveSubscriptions(ctx context.Context, subscriptions ...push.Subscription) error
	ForgetSubscriptions(ctx context.Context, ids ...push.SubscriptionID) error
}

// rpc_planet_allegiance: the flag the account pledged, as join_server_usecase asks it.
type Allegiances interface {
	FlagOf(ctx context.Context, account links.AccountID) (nations.Flag, error)
}

type IDs interface {
	NewSubscriptionID() (push.SubscriptionID, error)
}

const timeout = 10 * time.Second

func New(clock cptime.Clock, store Store, allegiances Allegiances, ids IDs, transactioner cpatomic.Transactioner) *UseCase {
	return &UseCase{clock: clock, store: store, allegiances: allegiances, ids: ids, transactioner: transactioner}
}

type UseCase struct {
	clock         cptime.Clock
	store         Store
	allegiances   Allegiances
	ids           IDs
	transactioner cpatomic.Transactioner
}

// A browser kept already, from this account or another, is renewed: the endpoint is one browser. A sixth browser of
// the account forgets the oldest.
func (u *UseCase) Execute(ctx context.Context, account push.AccountID, browser push.Browser) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	flag, err := u.allegiances.FlagOf(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the adapter named it.
	}
	now := u.clock.Now()

	return u.transactioner.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // wrapped inside.
		subscription, err := u.subscription(ctx, account, browser, flag, now)
		if err != nil {
			return err
		}
		kept, err := u.store.SubscriptionsOf(ctx, account)
		if err != nil {
			return fmt.Errorf("failed to read the account's browsers: %w", err)
		}
		var crowded []push.SubscriptionID
		for _, oldest := range kept.Crowded(browser.Endpoint) {
			crowded = append(crowded, oldest.TakeSnapshot().ID)
		}
		if err := u.store.ForgetSubscriptions(ctx, crowded...); err != nil {
			return fmt.Errorf("failed to forget the account's oldest browser: %w", err)
		}
		if err := u.store.SaveSubscriptions(ctx, subscription); err != nil {
			return fmt.Errorf("failed to keep the browser: %w", err)
		}
		return nil
	})
}

func (u *UseCase) subscription(
	ctx context.Context, account push.AccountID, browser push.Browser, flag nations.Flag, now time.Time,
) (push.Subscription, error) {
	kept, err := u.store.SubscriptionOf(ctx, browser.Endpoint)
	if err == nil {
		return kept.Renewed(account, browser, flag, now) //nolint:wrapcheck // the rule named it.
	}
	if !errors.Is(err, push.ErrNoSubscription) {
		return push.Subscription{}, fmt.Errorf("failed to read the browser: %w", err)
	}
	id, err := u.ids.NewSubscriptionID()
	if err != nil {
		return push.Subscription{}, fmt.Errorf("failed to get a subscription id: %w", err)
	}
	return push.Subscribe(id, account, browser, flag, now) //nolint:wrapcheck // the rule named it.
}
