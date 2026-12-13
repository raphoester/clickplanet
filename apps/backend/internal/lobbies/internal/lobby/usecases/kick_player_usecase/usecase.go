package kick_player_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
)

func New(lobbies lobbytx.Runner) *UseCase {
	return &UseCase{lobbies: lobbies}
}

// UseCase: the organiser sends a player out of its lobby for good.
type UseCase struct {
	lobbies lobbytx.Runner
}

func (u *UseCase) Execute(ctx context.Context, by lobby.AccountID, id lobby.ID, account lobby.AccountID) error {
	return u.lobbies.Change(ctx, id, func(l *lobby.Lobby) error { return l.Kick(by, account) }) //nolint:wrapcheck // the lobby says why.
}
