package join_clash_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Rules interface {
	Rules(ctx context.Context) (clash.Rules, error)
}

type Store interface {
	OpeningBet(ctx context.Context, id clash.ID) (string, clash.Bet, error)
	Allowance(ctx context.Context, account clash.AccountID, now time.Time) (clash.Allowance, error)
}

type Ports struct {
	Tiles interface {
		HeldNear(ctx context.Context, account clash.AccountID, epicentre clash.TileID) (string, []clash.TileID, error)
	}
	Allegiances interface {
		CountryOf(ctx context.Context, account clash.AccountID) (clash.Country, error)
	}
	Levels interface {
		LevelOf(ctx context.Context, account clash.AccountID) (uint32, error)
	}
}

func New(clashes clashtx.Runner, rules Rules, store Store, ports Ports, clock cptime.Clock) *UseCase {
	return &UseCase{clashes: clashes, rules: rules, store: store, ports: ports, clock: clock}
}

type UseCase struct {
	clashes clashtx.Runner
	rules   Rules
	store   Store
	ports   Ports
	clock   cptime.Clock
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
	board, bet, err := u.store.OpeningBet(ctx, id)
	if err != nil {
		return err //nolint:wrapcheck // the store names the clash.
	}
	var held []clash.TileID
	if bet.Count > 0 {
		var current string
		current, held, err = u.ports.Tiles.HeldNear(ctx, account, bet.Epicentre)
		if err != nil {
			return err //nolint:wrapcheck // the port names the account.
		}
		if current != board {
			held = nil
		}
		bet.Count = min(bet.Count, rules.Snapshot().MostBet, uint32(len(held))) //nolint:gosec // bounded by the board.
	}
	now := u.clock.Now()
	return u.clashes.Run(ctx, func(ctx context.Context, tx *clashtx.Tx) error { //nolint:wrapcheck // the transaction says what failed.
		if err := tx.Seat(ctx, account, id, now); err != nil {
			return err //nolint:wrapcheck // the seat says why.
		}
		day, err := u.store.Allowance(ctx, account, now)
		if err != nil {
			return err //nolint:wrapcheck // the store names the account.
		}
		target, err := tx.Clash(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // the store names the clash.
		}
		seated := target.Seats(account)
		if !seated {
			if err := rules.CheckJoin(day); err != nil {
				return err //nolint:wrapcheck // the rule says why.
			}
		}
		if err := target.JoinFrom(account, country, level, clash.NetworkOf(cpctx.RateLimitKey(ctx)), rules); err != nil {
			return err //nolint:wrapcheck // the clash says why.
		}
		if !seated && bet.Count > 0 {
			if err := target.SetBet(account, bet, board, held, rules); err != nil {
				return err //nolint:wrapcheck // the clash says why.
			}
		}
		return tx.Keep(ctx, target) //nolint:wrapcheck // the store names the clash.
	})
}
