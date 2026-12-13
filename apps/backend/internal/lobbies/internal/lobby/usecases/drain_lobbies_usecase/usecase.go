// Package drain_lobbies_usecase ends every lobby while the switch is off: no call is served, each lobby not over is
// cancelled, and the reconciler gives its locks back. A battle whose tiles are moving ends as it would.
package drain_lobbies_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/advance_lobbies_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Lobbies interface {
	Cancellable(ctx context.Context) ([]lobby.ID, error)
}

func New(
	lobbies lobbytx.Runner, store Lobbies, advance advance_lobbies_usecase.Executor, clock cptime.Clock,
) *UseCase {
	return &UseCase{lobbies: lobbies, store: store, advance: advance, clock: clock}
}

type UseCase struct {
	lobbies lobbytx.Runner
	store   Lobbies
	advance advance_lobbies_usecase.Executor
	clock   cptime.Clock
}

var _ advance_lobbies_usecase.Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) error {
	ids, err := u.store.Cancellable(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	var failed []error
	for _, id := range ids {
		err := u.lobbies.Change(ctx, id, func(l *lobby.Lobby) error { return l.Cancel(lobby.SwitchedOff, u.clock.Now()) })
		if err != nil && !errors.Is(err, lobby.ErrSettling) && !errors.Is(err, lobby.ErrOver) {
			failed = append(failed, fmt.Errorf("lobby %s: %w", id, err))
		}
	}
	return errors.Join(append(failed, u.advance.Execute(ctx))...)
}
