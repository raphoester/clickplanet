package set_bet_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
)

type Rules interface {
	Rules(ctx context.Context) (clash.Rules, error)
}

type Clashes interface {
	Clash(ctx context.Context, id clash.ID) (*clash.Clash, error)
}

type Tiles interface {
	Positions(ctx context.Context, tiles []clash.TileID) (string, clash.Positions, error)
	HeldNear(ctx context.Context, account clash.AccountID, country clash.Country, epicentre clash.TileID) (string, []clash.TileID, error)
}

func New(clashes clashtx.Runner, store Clashes, rules Rules, tiles Tiles) *UseCase {
	return &UseCase{clashes: clashes, store: store, rules: rules, tiles: tiles}
}

type UseCase struct {
	clashes clashtx.Runner
	store   Clashes
	rules   Rules
	tiles   Tiles
}

func (u *UseCase) Execute(ctx context.Context, account clash.AccountID, id clash.ID, bet clash.Bet) error {
	rules, err := u.rules.Rules(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	board, err := u.boardOf(ctx, bet.Epicentre)
	if err != nil {
		return err
	}
	held, err := u.held(ctx, account, id, bet)
	if err != nil {
		return err
	}
	return u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.SetBet(account, bet, board, held, rules) }) //nolint:wrapcheck // the clash says why.
}

func (u *UseCase) held(ctx context.Context, account clash.AccountID, id clash.ID, bet clash.Bet) ([]clash.TileID, error) {
	if bet.Count == 0 {
		return nil, nil
	}
	current, err := u.store.Clash(ctx, id)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store names the clash.
	}
	epicentre := current.Epicentre(account, bet)
	if epicentre == 0 {
		return nil, nil
	}
	board, tiles, err := u.tiles.HeldNear(ctx, account, current.CountryOf(account), epicentre)
	if err != nil {
		return nil, err //nolint:wrapcheck // the port names the account.
	}
	if board != current.Snapshot().Board {
		return nil, nil
	}
	return tiles, nil
}

func (u *UseCase) boardOf(ctx context.Context, epicentre clash.TileID) (string, error) {
	if epicentre == 0 {
		return "", nil
	}
	board, positions, err := u.tiles.Positions(ctx, []clash.TileID{epicentre})
	if errors.Is(err, clash.ErrPlanetRefused) {
		return "", fmt.Errorf("%w: tile %d is on no board", clash.ErrOtherBoard, epicentre)
	}
	if err != nil {
		return "", err //nolint:wrapcheck // the port names the tile.
	}
	if _, ok := positions.Position(epicentre); !ok {
		return "", fmt.Errorf("%w: tile %d is on no board", clash.ErrOtherBoard, epicentre)
	}
	return board, nil
}
