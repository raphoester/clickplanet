package cancel_lobby_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func New(lobbies lobbytx.Runner, clock cptime.Clock) *UseCase {
	return &UseCase{lobbies: lobbies, clock: clock}
}

// UseCase: the operator cancels a lobby. The reconciler gives its locks back; a lobby over is answered as it is.
type UseCase struct {
	lobbies lobbytx.Runner
	clock   cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, id lobby.ID) (lobby.Phase, error) {
	var phase lobby.Phase
	err := u.lobbies.Change(ctx, id, func(l *lobby.Lobby) error {
		if over := l.Snapshot().Phase; over.Over() {
			phase = over
			return nil
		}
		if err := l.Cancel(lobby.OperatorCalled, u.clock.Now()); err != nil {
			return err //nolint:wrapcheck // the lobby says why.
		}
		phase = l.Snapshot().Phase
		return nil
	})
	return phase, err //nolint:wrapcheck // the transaction says what failed.
}
