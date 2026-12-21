package checkouts

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Store interface {
	Save(ctx context.Context, checkout Checkout) error
	// Every page opened for the target, the first first.
	OfTarget(ctx context.Context, target orders.Target) ([]Checkout, error)
}

// Removals cover checkouts and subscription notices that arrive after a flag was removed.
type Removals interface {
	Remove(ctx context.Context, target orders.Target, at time.Time) error
	Removed(ctx context.Context, order orders.Snapshot) (bool, error)
}
