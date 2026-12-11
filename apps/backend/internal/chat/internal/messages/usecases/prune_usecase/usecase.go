package prune_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// The messages stay: only who sent them from where goes.
type Addresses interface {
	ForgetAddressesBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

type Pruner interface {
	DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

type Executor interface {
	Execute(ctx context.Context) (int64, error)
}

const timeout = 30 * time.Second

func New(clock cptime.Clock, retention time.Duration, addresses Addresses, pruners ...Pruner) *UseCase {
	return &UseCase{clock: clock, retention: retention, addresses: addresses, pruners: pruners}
}

type UseCase struct {
	clock     cptime.Clock
	retention time.Duration
	addresses Addresses
	pruners   []Pruner
}

var _ Executor = (*UseCase)(nil)

// The rows changed: the messages whose address went, and the rows deleted.
func (u *UseCase) Execute(ctx context.Context) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cutoff := u.clock.Now().Add(-u.retention)
	total, err := u.addresses.ForgetAddressesBefore(ctx, cutoff)
	if err != nil {
		return total, fmt.Errorf("failed to forget the chat's old addresses: %w", err)
	}
	for _, pruner := range u.pruners {
		deleted, err := pruner.DeleteBefore(ctx, cutoff)
		total += deleted
		if err != nil {
			return total, fmt.Errorf("failed to prune the chat: %w", err)
		}
	}
	return total, nil
}
