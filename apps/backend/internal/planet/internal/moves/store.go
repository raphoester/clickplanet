package moves

import (
	"context"
	"time"
)

// Acquisition prompts have no bearing on whether a move has been spent.
type Store interface {
	Offer(ctx context.Context, account AccountID, flag string, at time.Time) (bool, error)
	Offered(ctx context.Context, flag string) ([]AccountID, error)
	Waiting(ctx context.Context, account AccountID, since time.Time) ([]string, error)
	Dismiss(ctx context.Context, account AccountID, flag string, at time.Time) error
	Usage(ctx context.Context, account AccountID, window Window) (Usage, error)
	Spend(ctx context.Context, account AccountID, window Window, flag string, at time.Time) error
}

type Usage struct {
	Used       bool
	CurrentMap bool
}
