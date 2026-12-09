package unsubscribe_push_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

type Store interface {
	SubscriptionOf(ctx context.Context, endpoint push.Endpoint) (push.Subscription, error)
	ForgetSubscriptions(ctx context.Context, ids ...push.SubscriptionID) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store Store
}

// The endpoint is the browser's own secret: whoever holds it may stop the alerts, whatever account kept it. One never
// kept is no error.
func (u *UseCase) Execute(ctx context.Context, endpoint push.Endpoint) error {
	kept, err := u.store.SubscriptionOf(ctx, endpoint)
	if errors.Is(err, push.ErrNoSubscription) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to read the browser: %w", err)
	}
	if err := u.store.ForgetSubscriptions(ctx, kept.TakeSnapshot().ID); err != nil {
		return fmt.Errorf("failed to forget the browser: %w", err)
	}
	return nil
}
