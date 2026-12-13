package set_bet_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
)

type Rules interface {
	Rules(ctx context.Context) (lobby.Rules, error)
}

func New(lobbies lobbytx.Runner, rules Rules) *UseCase {
	return &UseCase{lobbies: lobbies, rules: rules}
}

// UseCase: the player sets its bet. Every ready mark is cleared.
type UseCase struct {
	lobbies lobbytx.Runner
	rules   Rules
}

func (u *UseCase) Execute(ctx context.Context, account lobby.AccountID, id lobby.ID, bet lobby.Bet) error {
	rules, err := u.rules.Rules(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	return u.lobbies.Change(ctx, id, func(l *lobby.Lobby) error { return l.SetBet(account, bet, rules) }) //nolint:wrapcheck // the lobby says why.
}
