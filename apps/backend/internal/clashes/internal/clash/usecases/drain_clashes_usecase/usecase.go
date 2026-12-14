// Package drain_clashes_usecase ends every clash while the switch is off: no call is served, each clash not over is
// cancelled, and the reconciler gives its locks back. A clash whose tiles are moving ends as it would.
package drain_clashes_usecase

import (
	"context"
	"errors"
	"fmt"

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
) *UseCase {
	return &UseCase{clashes: clashes, store: store, advance: advance, clock: clock}
}

type UseCase struct {
	clashes clashtx.Runner
	store   Clashes
	advance advance_clashes_usecase.Executor
	clock   cptime.Clock
}

var _ advance_clashes_usecase.Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) error {
	ids, err := u.store.Cancellable(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	var failed []error
	for _, id := range ids {
		err := u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.Cancel(clash.SwitchedOff, u.clock.Now()) })
		if err != nil && !errors.Is(err, clash.ErrSettling) && !errors.Is(err, clash.ErrOver) {
			failed = append(failed, fmt.Errorf("clash %s: %w", id, err))
		}
	}
	return errors.Join(append(failed, u.advance.Execute(ctx))...)
}
