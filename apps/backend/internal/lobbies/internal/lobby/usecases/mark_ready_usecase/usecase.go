package mark_ready_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
)

func New(lobbies lobbytx.Runner) *UseCase {
	return &UseCase{lobbies: lobbies}
}

// UseCase: the player is ready for the lobby as it is.
type UseCase struct {
	lobbies lobbytx.Runner
}

func (u *UseCase) Execute(ctx context.Context, account lobby.AccountID, id lobby.ID) error {
	return u.lobbies.Change(ctx, id, func(l *lobby.Lobby) error { return l.MarkReady(account) }) //nolint:wrapcheck // the lobby says why.
}
