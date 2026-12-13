package lock_lobby_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
)

func New(lobbies lobbytx.Runner) *UseCase {
	return &UseCase{lobbies: lobbies}
}

// UseCase: the organiser locks a full lobby whose players are all ready. The reconciler then locks each bet.
type UseCase struct {
	lobbies lobbytx.Runner
}

func (u *UseCase) Execute(ctx context.Context, by lobby.AccountID, id lobby.ID) error {
	return u.lobbies.Change(ctx, id, func(l *lobby.Lobby) error { return l.Lock(by) }) //nolint:wrapcheck // the lobby says why.
}
