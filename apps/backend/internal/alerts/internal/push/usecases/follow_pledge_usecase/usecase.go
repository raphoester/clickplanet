package follow_pledge_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

type Store interface {
	SubscriptionsOf(ctx context.Context, account push.AccountID) (push.Subscriptions, error)
	SaveSubscriptions(ctx context.Context, subscriptions ...push.Subscription) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store Store
}

// Every browser of the account is alerted for the flag it pledged now. A pledge heard twice changes nothing.
func (u *UseCase) Execute(ctx context.Context, account push.AccountID, flag nations.Flag) error {
	kept, err := u.store.SubscriptionsOf(ctx, account)
	if err != nil {
		return fmt.Errorf("failed to read the account's browsers: %w", err)
	}
	var moved []push.Subscription
	for _, subscription := range kept {
		if subscription.Follow(flag) {
			moved = append(moved, subscription)
		}
	}
	if err := u.store.SaveSubscriptions(ctx, moved...); err != nil {
		return fmt.Errorf("failed to move the account's browsers to its flag: %w", err)
	}
	return nil
}
