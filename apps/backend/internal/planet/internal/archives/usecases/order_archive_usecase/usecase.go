package order_archive_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Resets interface {
	Of(ctx context.Context, id resets.ID) (resets.Reset, error)
}

type Store interface {
	Before(ctx context.Context, at time.Time) (ledger.Position, error)
	Head(ctx context.Context) (ledger.Position, error)
	Count(ctx context.Context, before ledger.Position) (archives.Count, error)
	Order(ctx context.Context, order archives.Order) error
}

type Command struct {
	Reset  resets.ID
	DryRun bool
}

type Executor interface {
	Execute(ctx context.Context, command Command) (archives.Count, error)
}

func New(resets Resets, store Store, clock cptime.Clock) *UseCase {
	return &UseCase{resets: resets, store: store, clock: clock}
}

// UseCase orders every row before a reset's map to R2, and counts what moves. The archive's runner moves them.
type UseCase struct {
	resets Resets
	store  Store
	clock  cptime.Clock
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context, command Command) (archives.Count, error) {
	reset, err := u.resets.Of(ctx, command.Reset)
	if err != nil {
		return archives.Count{}, err //nolint:wrapcheck // the store names the reset.
	}
	before, err := u.store.Before(ctx, reset.At)
	if err != nil {
		return archives.Count{}, err //nolint:wrapcheck // the store names the read.
	}
	head, err := u.store.Head(ctx)
	if err != nil {
		return archives.Count{}, err //nolint:wrapcheck // the store names the read.
	}
	order, err := archives.Ordered(reset, before, head, u.clock.Now())
	if err != nil {
		return archives.Count{}, fmt.Errorf("%q: %w", reset.ID, err)
	}
	if !command.DryRun {
		if err := u.store.Order(ctx, order); err != nil {
			return archives.Count{}, err //nolint:wrapcheck // the store names the reset.
		}
	}
	return u.store.Count(ctx, before) //nolint:wrapcheck // the store names the position.
}

// Off refuses every order: no bucket keeps the files.
type Off struct{}

var _ Executor = Off{}

func (Off) Execute(context.Context, Command) (archives.Count, error) {
	return archives.Count{}, archives.ErrOff
}
