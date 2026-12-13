package join_lobby_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Rules interface {
	Rules(ctx context.Context) (lobby.Rules, error)
}

type Allowances interface {
	Allowance(ctx context.Context, account lobby.AccountID, now time.Time) (lobby.Allowance, error)
}

type Allegiances interface {
	CountryOf(ctx context.Context, account lobby.AccountID) (lobby.Country, error)
}

func New(lobbies lobbytx.Runner, rules Rules, allowances Allowances, allegiances Allegiances, clock cptime.Clock) *UseCase {
	return &UseCase{lobbies: lobbies, rules: rules, allowances: allowances, allegiances: allegiances, clock: clock}
}

// UseCase seats a player for its flag, with a bet of 0. The player leaves the open lobby it waited in.
type UseCase struct {
	lobbies     lobbytx.Runner
	rules       Rules
	allowances  Allowances
	allegiances Allegiances
	clock       cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, account lobby.AccountID, id lobby.ID) error {
	rules, err := u.rules.Rules(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	country, err := u.allegiances.CountryOf(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the port names the account.
	}
	now := u.clock.Now()
	return u.lobbies.Run(ctx, func(ctx context.Context, tx *lobbytx.Tx) error { //nolint:wrapcheck // the transaction says what failed.
		if err := tx.Seat(ctx, account, id, now); err != nil {
			return err //nolint:wrapcheck // the seat says why.
		}
		day, err := u.allowances.Allowance(ctx, account, now)
		if err != nil {
			return err //nolint:wrapcheck // the store names the account.
		}
		target, err := tx.Lobby(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // the store names the lobby.
		}
		if !target.Seats(account) {
			if err := rules.CheckJoin(day); err != nil {
				return err //nolint:wrapcheck // the rule says why.
			}
		}
		if err := target.Join(account, country, rules); err != nil {
			return err //nolint:wrapcheck // the lobby says why.
		}
		return tx.Keep(ctx, target) //nolint:wrapcheck // the store names the lobby.
	})
}
