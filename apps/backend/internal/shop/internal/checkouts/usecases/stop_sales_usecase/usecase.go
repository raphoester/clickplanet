package stop_sales_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

type Gateway interface {
	Expire(ctx context.Context, id checkouts.SessionID) error
	Cancel(ctx context.Context, id renewals.SubscriptionID) error
}

type UseCase struct {
	Clock    cptime.Clock
	Pages    checkouts.Store
	Renewals renewals.Store
	Gateway  Gateway
}

func (u UseCase) Execute(ctx context.Context, target orders.Target, through time.Time) error {
	var failures []error
	pages, err := u.Pages.OfTarget(ctx, target)
	if err != nil {
		failures = append(failures, fmt.Errorf("read pages: %w", err))
	}
	for _, page := range pages {
		if id, ok := page.Expirable(u.Clock.Now()); ok && !page.TakeSnapshot().OpenedAt.After(through) {
			if err := u.Gateway.Expire(ctx, id); err != nil {
				failures = append(failures, fmt.Errorf("expire page: %w", err))
			}
		}
	}
	renewing, err := u.Renewals.OfTarget(ctx, target)
	if err != nil {
		failures = append(failures, fmt.Errorf("read renewals: %w", err))
	}
	for _, renewal := range renewing {
		if id, ok := renewal.Cancellable(); ok && !renewal.TakeSnapshot().Order.AgreedAt.After(through) {
			if err := u.Gateway.Cancel(ctx, id); err != nil {
				failures = append(failures, fmt.Errorf("cancel renewal: %w", err))
			}
		}
	}
	return errors.Join(failures...)
}
