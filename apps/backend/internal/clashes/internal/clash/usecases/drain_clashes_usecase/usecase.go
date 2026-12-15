// Package drain_clashes_usecase ends every clash while the switch is off: no call is served, each clash not over is
// cancelled, and the reconciler gives its locks back. A clash whose tiles are moving ends as it would.
package drain_clashes_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/advance_clashes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Clashes interface {
	Cancellable(ctx context.Context) ([]clash.ID, error)
}

func New(
	clashes clashtx.Runner, store Clashes, advance advance_clashes_usecase.Executor, clock cptime.Clock,
	stepTimeout time.Duration,
) *UseCase {
	return &UseCase{clashes: clashes, store: store, advance: advance, clock: clock, stepTimeout: stepTimeout}
}

type UseCase struct {
	clashes clashtx.Runner
	store   Clashes
	advance advance_clashes_usecase.Executor
	clock   cptime.Clock

	stepTimeout time.Duration
}

var _ advance_clashes_usecase.Executor = (*UseCase)(nil)

// Execute cancels each clash, each call cut after stepTimeout, then lets the reconciler step them. Called with a
// context done, it only lets the reconciler wait for its steps.
func (u *UseCase) Execute(ctx context.Context) error {
	if ctx.Err() != nil {
		return u.advance.Execute(ctx) //nolint:wrapcheck // the reconciler's own errors.
	}
	read, cancel := context.WithTimeout(ctx, u.stepTimeout)
	ids, err := u.store.Cancellable(read)
	cancel()
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	var failed []error
	for _, id := range ids {
		if err := u.cancel(ctx, id); err != nil {
			failed = append(failed, err)
		}
	}
	return errors.Join(append(failed, u.advance.Execute(ctx))...)
}

func (u *UseCase) cancel(ctx context.Context, id clash.ID) error {
	ctx, cancel := context.WithTimeout(ctx, u.stepTimeout)
	defer cancel()
	err := u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.Cancel(clash.SwitchedOff, u.clock.Now()) })
	if err != nil && !errors.Is(err, clash.ErrSettling) && !errors.Is(err, clash.ErrOver) {
		return fmt.Errorf("clash %s: %w", id, err)
	}
	return nil
}
