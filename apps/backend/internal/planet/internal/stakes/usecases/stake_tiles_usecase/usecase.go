package stake_tiles_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

type Tiles interface {
	During(write func(on clicks.Stage))
	Stake(stake clicks.StakeID, account stakes.AccountID, epicentre uint32, count int) ([]uint32, error)
	Flush(ctx context.Context) error
}

type In struct {
	Stake     stakes.ID
	Account   stakes.AccountID
	Epicentre uint32
	Count     int
}

type Out struct {
	Board clicks.BoardID
	Tiles []uint32
}

type UseCase struct {
	Desk  stakes.Desk
	Tiles Tiles
}

func (u UseCase) Execute(ctx context.Context, in In) (Out, error) {
	var out Out
	err := u.Desk.Hold(ctx, in.Stake, func(stake stakes.Stake) error {
		var err error
		u.Tiles.During(func(on clicks.Stage) {
			out.Board = on.Board
			out.Tiles, err = u.stake(ctx, stake, in)
		})
		return err
	})
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the desk names it.
	}
	return out, nil
}

func (u UseCase) stake(ctx context.Context, stake stakes.Stake, in In) ([]uint32, error) {
	if bet, placed := stake.Kept(in.Account); placed {
		return bet.Tiles, nil
	}
	if err := stake.CheckBet(in.Account, in.Epicentre, in.Count); err != nil {
		return nil, err //nolint:wrapcheck // the stake names it.
	}
	tiles, err := u.Tiles.Stake(in.Stake, in.Account, in.Epicentre, in.Count)
	if err != nil {
		return nil, fmt.Errorf("could not stake the tiles: %w", err)
	}
	if err := u.Tiles.Flush(ctx); err != nil {
		return nil, fmt.Errorf("could not keep the staked tiles: %w", err)
	}
	placed := stake.Placed(stakes.Bet{Account: in.Account, Epicentre: in.Epicentre, Tiles: tiles}, u.Desk.Clock.Now())
	if err := u.Desk.Keep(ctx, placed); err != nil {
		return nil, err //nolint:wrapcheck // the desk names it.
	}
	return tiles, nil
}
