package mark_ready_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
)

type Clashes interface {
	Clash(ctx context.Context, id clash.ID) (*clash.Clash, error)
}

type Tiles interface {
	HeldNear(ctx context.Context, account clash.AccountID, epicentre clash.TileID) (string, []clash.TileID, error)
}

func New(clashes clashtx.Runner, store Clashes, tiles Tiles) *UseCase {
	return &UseCase{clashes: clashes, store: store, tiles: tiles}
}

// UseCase: the player is ready; its stake is picked again from the tiles it holds now, and kept even when refused.
type UseCase struct {
	clashes clashtx.Runner
	store   Clashes
	tiles   Tiles
}

func (u *UseCase) Execute(ctx context.Context, account clash.AccountID, id clash.ID) error {
	held, err := u.held(ctx, account, id)
	if err != nil {
		return err
	}
	if err := u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.Restake(account, held) }); err != nil {
		return err //nolint:wrapcheck // the clash says why.
	}
	return u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.MarkReady(account) }) //nolint:wrapcheck // the clash says why.
}

// held is copied from set_bet_usecase's: a bet changed in between clears the ready mark this restake gives.
func (u *UseCase) held(ctx context.Context, account clash.AccountID, id clash.ID) ([]clash.TileID, error) {
	current, err := u.store.Clash(ctx, id)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store names the clash.
	}
	snapshot := current.Snapshot()
	var bet clash.Bet
	for _, player := range snapshot.Players {
		if player.Account == account {
			bet = player.Bet
		}
	}
	epicentre := current.Epicentre(account, bet)
	if bet.Count == 0 || epicentre == 0 {
		return nil, nil
	}
	board, tiles, err := u.tiles.HeldNear(ctx, account, epicentre)
	if err != nil {
		return nil, err //nolint:wrapcheck // the port names the account.
	}
	if board != snapshot.Board {
		return nil, nil
	}
	return tiles, nil
}
