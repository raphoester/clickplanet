package leave_lobby_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func New(lobbies lobbytx.Runner, clock cptime.Clock) *UseCase {
	return &UseCase{lobbies: lobbies, clock: clock}
}

// UseCase: the player leaves an open lobby. The organiser leaving cancels it.
type UseCase struct {
	lobbies lobbytx.Runner
	clock   cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, account lobby.AccountID, id lobby.ID) error {
	return u.lobbies.Change(ctx, id, func(l *lobby.Lobby) error { return l.Leave(account, u.clock.Now()) }) //nolint:wrapcheck // the lobby says why.
}
