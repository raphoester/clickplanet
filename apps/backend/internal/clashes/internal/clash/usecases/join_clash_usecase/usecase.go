package join_clash_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Rules interface {
	Rules(ctx context.Context) (clash.Rules, error)
}

type Allowances interface {
	Allowance(ctx context.Context, account clash.AccountID, now time.Time) (clash.Allowance, error)
}

// What the use case asks other modules: the player's flag and its level, as create asks them of the organiser.
type Ports struct {
	Allegiances interface {
		CountryOf(ctx context.Context, account clash.AccountID) (clash.Country, error)
	}
	Levels interface {
		LevelOf(ctx context.Context, account clash.AccountID) (uint32, error)
	}
}

func New(clashes clashtx.Runner, rules Rules, allowances Allowances, ports Ports, clock cptime.Clock) *UseCase {
	return &UseCase{clashes: clashes, rules: rules, allowances: allowances, ports: ports, clock: clock}
}

// UseCase seats a player for its flag, with a bet of 0. The player leaves the open clash it waited in.
type UseCase struct {
	clashes    clashtx.Runner
	rules      Rules
	allowances Allowances
	ports      Ports
	clock      cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, account clash.AccountID, id clash.ID) error {
	rules, err := u.rules.Rules(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	country, err := u.ports.Allegiances.CountryOf(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the port names the account.
	}
	level, err := u.ports.Levels.LevelOf(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the port names the account.
	}
	now := u.clock.Now()
	return u.clashes.Run(ctx, func(ctx context.Context, tx *clashtx.Tx) error { //nolint:wrapcheck // the transaction says what failed.
		if err := tx.Seat(ctx, account, id, now); err != nil {
			return err //nolint:wrapcheck // the seat says why.
		}
		day, err := u.allowances.Allowance(ctx, account, now)
		if err != nil {
			return err //nolint:wrapcheck // the store names the account.
		}
		target, err := tx.Clash(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // the store names the clash.
		}
		if !target.Seats(account) {
			if err := rules.CheckJoin(day); err != nil {
				return err //nolint:wrapcheck // the rule says why.
			}
		}
		if err := target.Join(account, country, level, rules); err != nil {
			return err //nolint:wrapcheck // the clash says why.
		}
		return tx.Keep(ctx, target) //nolint:wrapcheck // the store names the clash.
	})
}
